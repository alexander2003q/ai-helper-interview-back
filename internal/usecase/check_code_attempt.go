package usecase

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/ports"
)

const maxCodeLength = 32000

type CheckCodeInput struct {
	QuestionnaireID string
	TaskID          int
	Code            string
}

func (i CheckCodeInput) Validate() error {
	if strings.TrimSpace(i.Code) == "" {
		return &domain.ValidationError{
			Field:   "code",
			Message: "must not be empty",
		}
	}
	if utf8.RuneCountInString(i.Code) > maxCodeLength {
		return &domain.ValidationError{
			Field:   "code",
			Message: "must not be longer than 32000 characters",
		}
	}

	return nil
}

type CheckCodeAttempt struct {
	sessions ports.TrainingSessionStore
	executor ports.CodeExecutor
}

func NewCheckCodeAttempt(
	sessions ports.TrainingSessionStore,
	executor ports.CodeExecutor,
) *CheckCodeAttempt {
	return &CheckCodeAttempt{
		sessions: sessions,
		executor: executor,
	}
}

func (uc *CheckCodeAttempt) Execute(
	ctx context.Context,
	input CheckCodeInput,
) (domain.CodeAttempt, error) {
	if err := input.Validate(); err != nil {
		return domain.CodeAttempt{}, err
	}

	session, err := uc.sessions.Load(ctx, input.QuestionnaireID)
	if err != nil {
		return domain.CodeAttempt{}, err
	}

	task, ok := session.CodeTasks[input.TaskID]
	if !ok {
		return domain.CodeAttempt{}, domain.ErrTaskNotFound
	}
	if task.Solved || task.AttemptsUsed >= session.AttemptsPerTask {
		return domain.CodeAttempt{}, domain.ErrAttemptsExhausted
	}

	results, err := uc.executor.Execute(ctx, task.Task, input.Code)
	if err != nil {
		return domain.CodeAttempt{}, err
	}
	if len(results) != len(task.Task.Tests) {
		return domain.CodeAttempt{}, fmt.Errorf("%w: incomplete test report", ports.ErrCodeExecution)
	}

	passed := true
	for _, result := range results {
		if !result.Passed {
			passed = false
		}
	}

	task.AttemptsUsed++
	task.Solved = passed
	session.CodeTasks[input.TaskID] = task
	if err := uc.sessions.Save(ctx, session); err != nil {
		return domain.CodeAttempt{}, err
	}

	attempt := domain.CodeAttempt{
		Passed:       passed,
		Attempt:      task.AttemptsUsed,
		AttemptsLeft: session.AttemptsPerTask - task.AttemptsUsed,
		Results:      results,
	}
	if passed || attempt.AttemptsLeft == 0 {
		solution := task.Task.Solution
		attempt.Solution = &solution
	}

	return attempt, nil
}
