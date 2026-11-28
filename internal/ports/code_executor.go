package ports

import (
	"context"
	"errors"

	"ai-helper-interview/backend/internal/domain"
)

var ErrCodeExecution = errors.New("code execution failed")

type CodeExecutor interface {
	Execute(ctx context.Context, task domain.CodeTask, code string, test domain.CodeTest) (string, error)
}

type TrainingSessionStore interface {
	Save(ctx context.Context, session domain.TrainingSession) error
	Load(ctx context.Context, id string) (domain.TrainingSession, error)
}
