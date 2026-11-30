package memory

import (
	"context"
	"fmt"

	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/ports"
)

// TrainingGenerator builds a questionnaire from the in-memory fixtures.
// Production uses one Yandex request; tests stay local.
type TrainingGenerator struct {
	questions *TheoryQuestionGenerator
	codeTasks *CodeTaskGenerator
}

func NewTrainingGenerator() *TrainingGenerator {
	return &TrainingGenerator{
		questions: NewTheoryQuestionGenerator(),
		codeTasks: NewCodeTaskGenerator(),
	}
}

func (g *TrainingGenerator) Generate(
	ctx context.Context,
	input domain.CreateQuestionnaireInput,
) ([]domain.Question, []domain.CodeTask, error) {
	var questions []domain.Question
	if domain.TrainingRequested(input.Config.Theory) {
		generated, err := g.questions.Generate(ctx, domain.TheoryGenerationInput{
			Topics:      input.Topics,
			FocusTopics: input.FocusTopics,
			Vacancy:     input.Vacancy,
			Level:       input.Level,
			Count:       input.Config.Theory.Count,
		})
		if err != nil {
			return nil, nil, err
		}
		if len(generated) != input.Config.Theory.Count {
			return nil, nil, fmt.Errorf(
				"%w: expected %d questions, got %d",
				ports.ErrQuestionGeneration,
				input.Config.Theory.Count,
				len(generated),
			)
		}
		questions = generated
	}

	var codeTasks []domain.CodeTask
	if domain.TrainingRequested(input.Config.Code) {
		codeTopics, codeFocus, err := domain.CodeCheckScope(input.Topics, input.FocusTopics)
		if err != nil {
			return nil, nil, err
		}

		hintsPerTask := 0
		if input.Config.Hints.Enabled {
			hintsPerTask = input.Config.Hints.PerTask
		}

		generated, err := g.codeTasks.Generate(ctx, domain.CodeGenerationInput{
			Topics:       codeTopics,
			FocusTopics:  codeFocus,
			Vacancy:      input.Vacancy,
			Level:        input.Level,
			Count:        input.Config.Code.Count,
			HintsPerTask: hintsPerTask,
		})
		if err != nil {
			return nil, nil, err
		}
		if len(generated) != input.Config.Code.Count {
			return nil, nil, fmt.Errorf(
				"%w: expected %d code tasks, got %d",
				ports.ErrQuestionGeneration,
				input.Config.Code.Count,
				len(generated),
			)
		}
		codeTasks = generated
	}

	return questions, codeTasks, nil
}
