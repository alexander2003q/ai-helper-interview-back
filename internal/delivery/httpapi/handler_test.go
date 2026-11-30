package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ai-helper-interview/backend/internal/delivery/httpapi"
	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/provider/memory"
	"ai-helper-interview/backend/internal/usecase"
)

func TestCreateQuestionnaire(t *testing.T) {
	t.Parallel()

	router := newTestRouter()
	body := []byte(`{
      "topics": ["JavaScript"],
      "focusTopics": [{"direction": "JavaScript", "topics": ["Промисы", "Массивы"]}],
      "vacancy": "JavaScript, асинхронность",
      "level": "middle",
      "responseFormat": "text",
      "trainingConfig": {
        "theory": {"enabled": true, "count": 8},
        "code": {"enabled": true, "count": 2},
        "hints": {"enabled": true, "perTask": 2},
        "attemptsPerTask": 3
      }
    }`)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/questionnaires", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://localhost:5173")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s", http.StatusAccepted, response.Code, response.Body.String())
	}

	if origin := response.Header().Get("Access-Control-Allow-Origin"); origin != "http://localhost:5173" {
		t.Fatalf("unexpected CORS origin: %q", origin)
	}

	var created struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if created.ID == "" || created.Status != "pending" {
		t.Fatalf("unexpected generation receipt: %+v", created)
	}

	payload := waitForQuestionnaire(t, router, created.ID)

	if payload.Topic != "JavaScript" || payload.Level != "Middle" {
		t.Fatalf("unexpected questionnaire metadata: %+v", payload)
	}

	if payload.AttemptsPerTask != 3 || !payload.Hints.Enabled || payload.Hints.PerTask != 2 {
		t.Fatalf("unexpected training settings: %+v", payload)
	}

	questions, codeTasks := 0, 0
	for _, task := range payload.Tasks {
		switch task.Kind {
		case "question":
			questions++
		case "code":
			codeTasks++
			if len(task.Hints) != 2 {
				t.Fatalf("expected 2 hints, got %d", len(task.Hints))
			}
		default:
			t.Fatalf("unexpected task kind %q", task.Kind)
		}
	}

	if payload.Total != 10 || questions != 8 || codeTasks != 2 {
		t.Fatalf(
			"expected 8 questions and 2 code tasks, got total=%d questions=%d code=%d",
			payload.Total,
			questions,
			codeTasks,
		)
	}
}

func TestCreateQuestionnaireCodeOnly(t *testing.T) {
	t.Parallel()

	router := newTestRouter()
	body := []byte(`{
      "topics": ["JavaScript"],
      "level": "junior",
      "responseFormat": "text",
      "trainingConfig": {
        "theory": {"enabled": false, "count": 8},
        "code": {"enabled": true, "count": 1},
        "hints": {"enabled": false, "perTask": 2},
        "attemptsPerTask": 1
      }
    }`)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/questionnaires", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s", http.StatusAccepted, response.Code, response.Body.String())
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	payload := waitForQuestionnaire(t, router, created.ID)

	if payload.Total != 1 || len(payload.Tasks) != 1 || payload.Tasks[0].Kind != "code" {
		t.Fatalf("expected one code task, got %+v", payload)
	}
	if payload.Hints.Enabled || payload.Hints.PerTask != 0 || len(payload.Tasks[0].Hints) != 0 {
		t.Fatalf("expected hints to be disabled, got %+v", payload)
	}
}

func TestCreateQuestionnaireRejectsCodeOutsideJavaScript(t *testing.T) {
	t.Parallel()

	router := newTestRouter()
	body := []byte(`{
      "topics": ["React"],
      "level": "middle",
      "responseFormat": "text",
      "trainingConfig": {
        "theory": {"enabled": false, "count": 0},
        "code": {"enabled": true, "count": 1},
        "hints": {"enabled": false, "perTask": 0},
        "attemptsPerTask": 1
      }
    }`)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/questionnaires", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnprocessableEntity, response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"field":"topics"`) {
		t.Fatalf("expected topics field, got %s", response.Body.String())
	}
}

func TestCreateQuestionnaireRequiresTask(t *testing.T) {
	t.Parallel()

	router := newTestRouter()
	body := []byte(`{
      "topics": ["React"],
      "level": "middle",
      "responseFormat": "text",
      "trainingConfig": {
        "theory": {"enabled": false, "count": 8},
        "code": {"enabled": false, "count": 2},
        "hints": {"enabled": true, "perTask": 2},
        "attemptsPerTask": 3
      }
    }`)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/questionnaires", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnprocessableEntity, response.Code, response.Body.String())
	}
}

func TestCreateQuestionnaireValidationError(t *testing.T) {
	t.Parallel()

	router := newTestRouter()
	body := []byte(`{"topics":[],"level":"middle","responseFormat":"text"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/questionnaires", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnprocessableEntity, response.Code, response.Body.String())
	}
}

func TestCORSAllowsSwaggerUI(t *testing.T) {
	t.Parallel()

	router := newTestRouter()
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/questionnaires", nil)
	request.Header.Set("Origin", "http://localhost:8081")
	request.Header.Set("Access-Control-Request-Method", http.MethodPost)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, response.Code)
	}
	if origin := response.Header().Get("Access-Control-Allow-Origin"); origin != "http://localhost:8081" {
		t.Fatalf("unexpected CORS origin: %q", origin)
	}
}

func TestCheckCodeAttempt(t *testing.T) {
	t.Parallel()

	router := newTestRouter()
	created := createCodeQuestionnaire(t, router)

	passed := postAttempt(t, router, created.ID, created.TaskID, "function uniqueValues(items) {\n  return [...new Set(items)]\n}")
	if !passed.Passed || passed.Solution == nil || passed.AttemptsLeft != 2 {
		t.Fatalf("expected a solved attempt, got %+v", passed)
	}
	if len(passed.Results) != 4 || !passed.Results[0].Passed {
		t.Fatalf("expected four passed tests, got %+v", passed.Results)
	}

	created = createCodeQuestionnaire(t, router)
	failed := postAttempt(t, router, created.ID, created.TaskID, "function uniqueValues(items) {\n  return items\n}")
	if failed.Passed || failed.Solution != nil || failed.AttemptsLeft != 2 {
		t.Fatalf("expected a failed attempt without a solution, got %+v", failed)
	}
	if failed.Results[0].Passed || failed.Results[0].Message == "" {
		t.Fatalf("expected the first test to fail with a message, got %+v", failed.Results[0])
	}

	postAttempt(t, router, created.ID, created.TaskID, "function uniqueValues(items) { return items }")
	last := postAttempt(t, router, created.ID, created.TaskID, "function uniqueValues(items) { return items }")
	if last.Passed || last.Solution == nil || last.AttemptsLeft != 0 {
		t.Fatalf("expected the solution after the last attempt, got %+v", last)
	}

	exhausted := postAttemptStatus(t, router, created.ID, created.TaskID, "function uniqueValues(items) { return items }")
	if exhausted != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, exhausted)
	}
}

func TestCreateQuestionnaireHidesCodeSolution(t *testing.T) {
	t.Parallel()

	router := newTestRouter()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/questionnaires", bytes.NewReader([]byte(`{
      "topics": ["JavaScript"],
      "level": "junior",
      "responseFormat": "text",
      "trainingConfig": {
        "theory": {"enabled": false, "count": 0},
        "code": {"enabled": true, "count": 1},
        "hints": {"enabled": false, "perTask": 0},
        "attemptsPerTask": 1
      }
    }`)))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s", http.StatusAccepted, response.Code, response.Body.String())
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/v1/questionnaires/"+created.ID, nil)
	response = httptest.NewRecorder()
	deadline := time.Now().Add(2 * time.Second)
	for {
		response = httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if strings.Contains(response.Body.String(), `"status":"ready"`) || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
		request = httptest.NewRequest(http.MethodGet, "/api/v1/questionnaires/"+created.ID, nil)
	}
	if strings.Contains(response.Body.String(), "new Set") || strings.Contains(response.Body.String(), "expected") {
		t.Fatalf("code task response leaks hidden data: %s", response.Body.String())
	}
}

type createdCodeTask struct {
	ID     string
	TaskID int
}

type attemptPayload struct {
	Passed       bool `json:"passed"`
	AttemptsLeft int  `json:"attemptsLeft"`
	Results      []struct {
		Passed  bool   `json:"passed"`
		Message string `json:"message"`
	} `json:"results"`
	Solution *struct {
		Code string `json:"code"`
	} `json:"solution"`
}

func createCodeQuestionnaire(t *testing.T, router http.Handler) createdCodeTask {
	t.Helper()

	request := httptest.NewRequest(http.MethodPost, "/api/v1/questionnaires", bytes.NewReader([]byte(`{
      "topics": ["JavaScript"],
      "level": "middle",
      "responseFormat": "text",
      "trainingConfig": {
        "theory": {"enabled": false, "count": 0},
        "code": {"enabled": true, "count": 1},
        "hints": {"enabled": false, "perTask": 0},
        "attemptsPerTask": 3
      }
    }`)))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("create questionnaire: status %d: %s", response.Code, response.Body.String())
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatalf("decode questionnaire: %v", err)
	}

	payload := waitForQuestionnaire(t, router, created.ID)
	if payload.ID == "" || len(payload.Tasks) != 1 {
		t.Fatalf("unexpected questionnaire: %+v", payload)
	}

	return createdCodeTask{ID: payload.ID, TaskID: payload.Tasks[0].ID}
}

type readyQuestionnaire struct {
	ID              string `json:"id"`
	Topic           string `json:"topic"`
	Level           string `json:"level"`
	Total           int    `json:"total"`
	AttemptsPerTask int    `json:"attemptsPerTask"`
	Hints           struct {
		Enabled bool `json:"enabled"`
		PerTask int  `json:"perTask"`
	} `json:"hints"`
	Tasks []struct {
		ID    int      `json:"id"`
		Kind  string   `json:"kind"`
		Hints []string `json:"hints"`
	} `json:"tasks"`
}

func waitForQuestionnaire(t *testing.T, router http.Handler, id string) readyQuestionnaire {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for {
		request := httptest.NewRequest(http.MethodGet, "/api/v1/questionnaires/"+id, nil)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("read questionnaire: status %d: %s", response.Code, response.Body.String())
		}

		var payload struct {
			Status        string             `json:"status"`
			Questionnaire readyQuestionnaire `json:"questionnaire"`
		}
		if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
			t.Fatalf("decode questionnaire: %v", err)
		}
		switch payload.Status {
		case "ready":
			return payload.Questionnaire
		case "failed":
			t.Fatalf("generation failed: %s", response.Body.String())
		}

		if time.Now().After(deadline) {
			t.Fatalf("questionnaire stayed %s", payload.Status)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func postAttempt(t *testing.T, router http.Handler, questionnaireID string, taskID int, code string) attemptPayload {
	t.Helper()

	response := postAttemptResponse(t, router, questionnaireID, taskID, code)
	if response.Code != http.StatusOK {
		t.Fatalf("check code: status %d: %s", response.Code, response.Body.String())
	}

	var payload attemptPayload
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode attempt: %v", err)
	}
	return payload
}

func postAttemptStatus(t *testing.T, router http.Handler, questionnaireID string, taskID int, code string) int {
	t.Helper()
	return postAttemptResponse(t, router, questionnaireID, taskID, code).Code
}

func postAttemptResponse(t *testing.T, router http.Handler, questionnaireID string, taskID int, code string) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(map[string]string{"code": code})
	if err != nil {
		t.Fatalf("marshal attempt: %v", err)
	}
	request := httptest.NewRequest(
		http.MethodPost,
		fmt.Sprintf("/api/v1/questionnaires/%s/tasks/%d/attempts", questionnaireID, taskID),
		bytes.NewReader(body),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

type fakeCodeExecutor struct{}

func (fakeCodeExecutor) Execute(
	_ context.Context,
	task domain.CodeTask,
	code string,
) ([]domain.CodeTestResult, error) {
	passed := strings.Contains(code, "new Set") || strings.Contains(code, "reduce")
	results := make([]domain.CodeTestResult, 0, len(task.Tests))
	for _, test := range task.Tests {
		result := domain.CodeTestResult{ID: test.ID, Title: test.Title, Passed: passed}
		if !passed {
			result.Message = "Проверка не пройдена"
		}
		results = append(results, result)
	}
	return results, nil
}

func newTestRouter() http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	sessions := memory.NewSessionStore()
	createQuestionnaire := usecase.NewCreateQuestionnaire(
		memory.NewTrainingGenerator(),
		sessions,
		logger,
	)
	checkCode := usecase.NewCheckCodeAttempt(sessions, fakeCodeExecutor{})
	handler := httpapi.NewQuestionnaireHandler(createQuestionnaire, checkCode, logger)

	return httpapi.NewRouter(
		handler,
		"http://localhost:5173,http://localhost:8081",
		logger,
	)
}
