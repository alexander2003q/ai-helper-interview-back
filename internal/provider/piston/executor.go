package piston

import (
	"context"
	"errors"
	"fmt"

	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/ports"
)

type Executor struct {
	client  *Client
	runners map[string]Runner
}

func NewExecutor(client *Client) *Executor {
	return &Executor{
		client:  client,
		runners: Runners(),
	}
}

func (e *Executor) Execute(
	ctx context.Context,
	task domain.CodeTask,
	code string,
) ([]domain.CodeTestResult, error) {
	runner, ok := e.runners[task.Language]
	if !ok {
		return nil, fmt.Errorf("%w: language %s is not supported", ports.ErrCodeExecution, task.Language)
	}

	program, err := runner.Build(task, code)
	if err != nil {
		return failAll(task, err.Error()), nil
	}

	stdout, err := e.client.Run(ctx, program)
	if err != nil {
		var failure *domain.ProgramFailure
		if errors.As(err, &failure) {
			return failAll(task, failure.Message), nil
		}
		return nil, err
	}

	return parseSuiteReport(task, stdout)
}
