package yandex

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"ai-helper-interview/backend/internal/config"
	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/ports"
)

// TrainingGenerator asks Yandex once for theory questions and code tasks.
// Each attempt has its own timeout, detached from the browser request.
type TrainingGenerator struct {
	client  *Client
	timeout time.Duration
}

func NewTrainingGenerator(cfg config.YandexConfig) *TrainingGenerator {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 4 * time.Minute
	}
	cfg.Timeout = timeout

	return &TrainingGenerator{
		client:  NewClient(cfg),
		timeout: timeout,
	}
}

func (g *TrainingGenerator) Generate(
	ctx context.Context,
	input domain.CreateQuestionnaireInput,
) ([]domain.Question, []domain.CodeTask, error) {
	questionCount := 0
	if domain.TrainingRequested(input.Config.Theory) {
		questionCount = input.Config.Theory.Count
	}

	taskCount := 0
	hintsPerTask := 0
	var codeInput domain.CodeGenerationInput
	if domain.TrainingRequested(input.Config.Code) {
		codeTopics, codeFocus, err := domain.CodeCheckScope(input.Topics, input.FocusTopics)
		if err != nil {
			return nil, nil, err
		}
		if input.Config.Hints.Enabled {
			hintsPerTask = input.Config.Hints.PerTask
		}
		taskCount = input.Config.Code.Count
		codeInput = domain.CodeGenerationInput{
			Topics:       codeTopics,
			FocusTopics:  codeFocus,
			Vacancy:      input.Vacancy,
			Level:        input.Level,
			Count:        taskCount,
			HintsPerTask: hintsPerTask,
		}
	}

	messages := trainingMessages(input, codeInput)
	schema := trainingSchema(questionCount, taskCount, hintsPerTask)
	var lastErr error

	for attempt := 1; attempt <= generationAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, nil, generationError(err)
		}

		attemptCtx, cancel := context.WithTimeout(ctx, g.timeout)
		content, err := g.client.Complete(
			attemptCtx,
			messages,
			trainingCompletionTokens(questionCount, taskCount),
			trainingSchemaName,
			schema,
		)
		cancel()
		if err != nil {
			if !isRetryable(err) {
				return nil, nil, generationError(err)
			}
			lastErr = err
			continue
		}

		questions, tasks, err := parseTraining(content, questionCount, taskCount, hintsPerTask)
		if err != nil {
			lastErr = err
			continue
		}
		if questionCount > 0 && len(questions) != questionCount {
			lastErr = fmt.Errorf("%w: expected %d questions, got %d", ports.ErrQuestionGeneration, questionCount, len(questions))
			continue
		}
		if taskCount > 0 && len(tasks) != taskCount {
			lastErr = fmt.Errorf("%w: expected %d code tasks, got %d", ports.ErrQuestionGeneration, taskCount, len(tasks))
			continue
		}

		return questions, tasks, nil
	}

	return nil, nil, generationError(lastErr)
}

func parseTraining(raw string, questionCount, taskCount, hintsPerTask int) ([]domain.Question, []domain.CodeTask, error) {
	var envelope struct {
		Questions json.RawMessage `json:"questions"`
		Tasks     json.RawMessage `json:"tasks"`
	}
	if err := json.Unmarshal([]byte(unwrapJSON(raw)), &envelope); err != nil {
		return nil, nil, fmt.Errorf("model response is not valid training JSON: %w", err)
	}

	var questions []domain.Question
	if questionCount > 0 {
		encoded, err := json.Marshal(map[string]json.RawMessage{"questions": envelope.Questions})
		if err != nil {
			return nil, nil, err
		}
		questions, err = parseQuestions(string(encoded), questionCount)
		if err != nil {
			return nil, nil, err
		}
	}

	var tasks []domain.CodeTask
	if taskCount > 0 {
		encoded, err := json.Marshal(map[string]json.RawMessage{"tasks": envelope.Tasks})
		if err != nil {
			return nil, nil, err
		}
		tasks, err = parseCodeTasks(string(encoded), taskCount, hintsPerTask)
		if err != nil {
			return nil, nil, err
		}
	}

	return questions, tasks, nil
}
