package ports

import (
	"context"
	"errors"

	"ai-helper-interview/backend/internal/domain"
)

var ErrQuestionGeneration = errors.New("question generation failed")

type TheoryQuestionGenerator interface {
	Generate(ctx context.Context, input domain.TheoryGenerationInput) ([]domain.Question, error)
}

type CodeTaskGenerator interface {
	Generate(ctx context.Context, input domain.CodeGenerationInput) ([]domain.CodeTask, error)
}

// TrainingGenerator builds theory questions and code tasks for one questionnaire.
type TrainingGenerator interface {
	Generate(ctx context.Context, input domain.CreateQuestionnaireInput) ([]domain.Question, []domain.CodeTask, error)
}
