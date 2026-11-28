package piston

import (
	"context"
	"fmt"

	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/ports"
)

type Executor struct {
	client    *Client
	harnesses map[string]Harness
}

func NewExecutor(client *Client) *Executor {
	return &Executor{
		client:    client,
		harnesses: Harnesses(),
	}
}

func (e *Executor) Execute(
	ctx context.Context,
	task domain.CodeTask,
	code string,
	test domain.CodeTest,
) (string, error) {
	harness, ok := e.harnesses[task.Language]
	if !ok {
		return "", fmt.Errorf("%w: language %s is not supported", ports.ErrCodeExecution, task.Language)
	}

	program, err := harness.Build(task.EntryFunction, code, test.Input)
	if err != nil {
		return "", &domain.ProgramFailure{Message: err.Error()}
	}

	return e.client.Run(ctx, program)
}
