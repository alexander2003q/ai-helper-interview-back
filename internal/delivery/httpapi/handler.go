package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/ports"
	"ai-helper-interview/backend/internal/usecase"
)

const maxRequestBodySize = 1 << 20

type QuestionnaireHandler struct {
	createQuestionnaire *usecase.CreateQuestionnaire
	checkCodeAttempt    *usecase.CheckCodeAttempt
	logger              *slog.Logger
}

func NewQuestionnaireHandler(
	createQuestionnaire *usecase.CreateQuestionnaire,
	checkCodeAttempt *usecase.CheckCodeAttempt,
	logger *slog.Logger,
) *QuestionnaireHandler {
	return &QuestionnaireHandler{
		createQuestionnaire: createQuestionnaire,
		checkCodeAttempt:    checkCodeAttempt,
		logger:              logger,
	}
}

func (h *QuestionnaireHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", "")
		return
	}

	contentType := r.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "application/json") {
		writeError(
			w,
			http.StatusUnsupportedMediaType,
			"unsupported_media_type",
			"Content-Type must be application/json",
			"",
		)
		return
	}

	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodySize)

	var request createQuestionnaireRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body contains invalid JSON", "")
		return
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must contain one JSON object", "")
		return
	}

	generation, err := h.createQuestionnaire.Execute(r.Context(), request.toDomain())
	if err != nil {
		var validationError *domain.ValidationError
		if errors.As(err, &validationError) {
			writeError(
				w,
				http.StatusUnprocessableEntity,
				"validation_error",
				validationError.Message,
				validationError.Field,
			)
			return
		}

		h.logger.Error("create questionnaire failed", "error", err)

		if errors.Is(err, ports.ErrQuestionGeneration) {
			writeError(
				w,
				http.StatusBadGateway,
				"question_generation_failed",
				"could not generate questionnaire",
				"",
			)
			return
		}

		writeError(w, http.StatusInternalServerError, "internal_error", "internal server error", "")
		return
	}

	writeJSON(w, http.StatusAccepted, toGenerationResponse(generation))
}

func (h *QuestionnaireHandler) Get(w http.ResponseWriter, r *http.Request) {
	generation, err := h.createQuestionnaire.Get(r.Context(), r.PathValue("questionnaireID"))
	if err != nil {
		if errors.Is(err, domain.ErrSessionNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "questionnaire not found", "")
			return
		}

		h.logger.Error("read questionnaire failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "internal server error", "")
		return
	}

	writeJSON(w, http.StatusOK, toGenerationResponse(generation))
}

func (h *QuestionnaireHandler) CheckCode(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		writeError(
			w,
			http.StatusUnsupportedMediaType,
			"unsupported_media_type",
			"Content-Type must be application/json",
			"",
		)
		return
	}

	taskID, err := strconv.Atoi(r.PathValue("taskID"))
	if err != nil || taskID < 1 {
		writeError(w, http.StatusNotFound, "not_found", "code task not found", "")
		return
	}

	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodySize)

	var request checkCodeRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body contains invalid JSON", "")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must contain one JSON object", "")
		return
	}

	attempt, err := h.checkCodeAttempt.Execute(r.Context(), usecase.CheckCodeInput{
		QuestionnaireID: r.PathValue("questionnaireID"),
		TaskID:          taskID,
		Code:            request.Code,
	})
	if err != nil {
		h.writeCheckError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toCodeAttemptResponse(attempt))
}

func (h *QuestionnaireHandler) writeCheckError(w http.ResponseWriter, err error) {
	var validationError *domain.ValidationError
	if errors.As(err, &validationError) {
		writeError(
			w,
			http.StatusUnprocessableEntity,
			"validation_error",
			validationError.Message,
			validationError.Field,
		)
		return
	}

	if errors.Is(err, domain.ErrSessionNotFound) || errors.Is(err, domain.ErrTaskNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "code task not found", "")
		return
	}
	if errors.Is(err, domain.ErrAttemptsExhausted) {
		writeError(w, http.StatusConflict, "attempts_exhausted", "attempts are exhausted", "")
		return
	}
	if errors.Is(err, ports.ErrCodeExecution) {
		h.logger.Error("code execution failed", "error", err)
		writeError(w, http.StatusBadGateway, "code_execution_failed", "could not run code", "")
		return
	}

	h.logger.Error("check code failed", "error", err)
	writeError(w, http.StatusInternalServerError, "internal_error", "internal server error", "")
}
