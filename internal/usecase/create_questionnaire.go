package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/ports"
)

const sessionTTL = 2 * time.Hour

type CreateQuestionnaire struct {
	materials ports.TrainingGenerator
	sessions  ports.TrainingSessionStore
	logger    *slog.Logger
	now       func() time.Time
}

func NewCreateQuestionnaire(
	materials ports.TrainingGenerator,
	sessions ports.TrainingSessionStore,
	logger *slog.Logger,
) *CreateQuestionnaire {
	if logger == nil {
		logger = slog.Default()
	}

	return &CreateQuestionnaire{
		materials: materials,
		sessions:  sessions,
		logger:    logger,
		now:       time.Now,
	}
}

func (uc *CreateQuestionnaire) Execute(
	ctx context.Context,
	input domain.CreateQuestionnaireInput,
) (domain.Generation, error) {
	if err := input.Validate(); err != nil {
		return domain.Generation{}, err
	}

	input.Topics = trimTopics(input.Topics)
	input.FocusTopics = normalizeFocusTopics(input.FocusTopics)
	input.Vacancy = strings.TrimSpace(input.Vacancy)

	if domain.TrainingRequested(input.Config.Code) {
		if _, _, err := domain.CodeCheckScope(input.Topics, input.FocusTopics); err != nil {
			return domain.Generation{}, err
		}
	}

	questionnaireID := fmt.Sprintf("questionnaire-%d", uc.now().UTC().UnixNano())
	if err := uc.sessions.Save(ctx, domain.TrainingSession{
		ID:              questionnaireID,
		ExpiresAt:       uc.now().Add(sessionTTL),
		AttemptsPerTask: input.Config.AttemptsPerTask,
		Status:          domain.GenerationPending,
		CodeTasks:       map[int]domain.SessionCodeTask{},
	}); err != nil {
		return domain.Generation{}, err
	}

	go uc.generate(questionnaireID, input)

	return domain.Generation{
		ID:     questionnaireID,
		Status: domain.GenerationPending,
	}, nil
}

func (uc *CreateQuestionnaire) Get(ctx context.Context, id string) (domain.Generation, error) {
	session, err := uc.sessions.Load(ctx, id)
	if err != nil {
		return domain.Generation{}, err
	}

	generation := domain.Generation{
		ID:     session.ID,
		Status: session.Status,
	}
	if session.Status == domain.GenerationReady {
		questionnaire := session.Questionnaire
		generation.Questionnaire = &questionnaire
	}

	return generation, nil
}

func (uc *CreateQuestionnaire) generate(id string, input domain.CreateQuestionnaireInput) {
	defer func() {
		if recovered := recover(); recovered != nil {
			uc.logger.Error("questionnaire generation panicked", "id", id, "error", recovered)
			_ = uc.sessions.FinishGeneration(context.Background(), id, domain.Questionnaire{}, true)
		}
	}()

	questions, codeTasks, err := uc.materials.Generate(context.Background(), input)
	if err != nil {
		uc.logger.Error("questionnaire generation failed", "id", id, "error", err)
		_ = uc.sessions.FinishGeneration(context.Background(), id, domain.Questionnaire{}, true)
		return
	}

	assignTaskIDs(questions, codeTasks)

	hints := input.Config.Hints
	if !hints.Enabled {
		hints.PerTask = 0
	}

	questionnaire := domain.Questionnaire{
		ID:              id,
		Topic:           input.Topics[0],
		Topics:          input.Topics,
		Level:           input.Level.DisplayName(),
		ResponseFormat:  input.ResponseFormat,
		AttemptsPerTask: input.Config.AttemptsPerTask,
		Hints:           hints,
		Questions:       questions,
		CodeTasks:       codeTasks,
	}
	if err := uc.sessions.FinishGeneration(context.Background(), id, questionnaire, false); err != nil {
		uc.logger.Error("save questionnaire failed", "id", id, "error", err)
	}
}

func trimTopics(topics []string) []string {
	trimmed := make([]string, 0, len(topics))
	for _, topic := range topics {
		trimmed = append(trimmed, strings.TrimSpace(topic))
	}

	return trimmed
}

func normalizeFocusTopics(groups []domain.FocusTopicGroup) []domain.FocusTopicGroup {
	if len(groups) == 0 {
		return nil
	}

	normalized := make([]domain.FocusTopicGroup, 0, len(groups))
	for _, group := range groups {
		topics := make([]string, 0, len(group.Topics))
		for _, topic := range group.Topics {
			topics = append(topics, strings.TrimSpace(topic))
		}
		normalized = append(normalized, domain.FocusTopicGroup{
			Direction: strings.TrimSpace(group.Direction),
			Topics:    topics,
		})
	}

	return normalized
}

func assignTaskIDs(questions []domain.Question, codeTasks []domain.CodeTask) {
	nextID := 1
	for index := range questions {
		questions[index].ID = nextID
		nextID++
	}
	for index := range codeTasks {
		codeTasks[index].ID = nextID
		nextID++
	}
}
