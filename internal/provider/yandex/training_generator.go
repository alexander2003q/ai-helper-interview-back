package yandex

import (
	"context"
	"errors"
	"sync"
	"time"

	"ai-helper-interview/backend/internal/config"
	"ai-helper-interview/backend/internal/domain"
)

// TrainingGenerator asks Yandex separately for theory questions and code tasks.
// The two calls run at the same time. Neither call is repeated.
type TrainingGenerator struct {
	questions *TheoryQuestionGenerator
	codeTasks *CodeTaskGenerator
}

func NewTrainingGenerator(cfg config.YandexConfig) *TrainingGenerator {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 4 * time.Minute
	}

	return &TrainingGenerator{
		questions: NewTheoryQuestionGenerator(cfg),
		codeTasks: NewCodeTaskGenerator(cfg),
	}
}

func (g *TrainingGenerator) Generate(
	ctx context.Context,
	input domain.CreateQuestionnaireInput,
) ([]domain.Question, []domain.CodeTask, error) {
	theory := domain.TrainingRequested(input.Config.Theory)
	code := domain.TrainingRequested(input.Config.Code)

	var theoryInput domain.TheoryGenerationInput
	if theory {
		theoryInput = domain.TheoryGenerationInput{
			Topics:      input.Topics,
			FocusTopics: input.FocusTopics,
			Vacancy:     input.Vacancy,
			Level:       input.Level,
			Count:       input.Config.Theory.Count,
		}
	}

	var codeInput domain.CodeGenerationInput
	if code {
		codeTopics, codeFocus, err := domain.CodeCheckScope(input.Topics, input.FocusTopics)
		if err != nil {
			return nil, nil, err
		}
		hintsPerTask := 0
		if input.Config.Hints.Enabled {
			hintsPerTask = input.Config.Hints.PerTask
		}
		codeInput = domain.CodeGenerationInput{
			Topics:       codeTopics,
			FocusTopics:  codeFocus,
			Vacancy:      input.Vacancy,
			Level:        input.Level,
			Count:        input.Config.Code.Count,
			HintsPerTask: hintsPerTask,
		}
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		questions   []domain.Question
		tasks       []domain.CodeTask
		questionErr error
		taskErr     error
		group       sync.WaitGroup
	)

	if theory {
		group.Add(1)
		go func() {
			defer group.Done()
			questions, questionErr = g.questions.Generate(ctx, theoryInput)
			if questionErr != nil {
				cancel()
			}
		}()
	}
	if code {
		group.Add(1)
		go func() {
			defer group.Done()
			tasks, taskErr = g.codeTasks.Generate(ctx, codeInput)
			if taskErr != nil {
				cancel()
			}
		}()
	}
	group.Wait()

	if err := firstGenerationError(questionErr, taskErr); err != nil {
		return nil, nil, err
	}

	return questions, tasks, nil
}

func firstGenerationError(questionErr, taskErr error) error {
	if questionErr != nil && !errors.Is(questionErr, context.Canceled) {
		return questionErr
	}
	if taskErr != nil && !errors.Is(taskErr, context.Canceled) {
		return taskErr
	}
	if questionErr != nil {
		return questionErr
	}

	return taskErr
}
