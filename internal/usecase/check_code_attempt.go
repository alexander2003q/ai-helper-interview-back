package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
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

	results := make([]domain.CodeTestResult, 0, len(task.Task.Tests))
	passed := true
	for _, test := range task.Task.Tests {
		result, err := uc.runTest(ctx, task.Task, input.Code, test)
		if err != nil {
			return domain.CodeAttempt{}, err
		}
		if !result.Passed {
			passed = false
		}
		results = append(results, result)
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

func (uc *CheckCodeAttempt) runTest(
	ctx context.Context,
	task domain.CodeTask,
	code string,
	test domain.CodeTest,
) (domain.CodeTestResult, error) {
	result := domain.CodeTestResult{ID: test.ID, Title: test.Title}
	actual, err := uc.executor.Execute(ctx, task, code, test)
	if err != nil {
		var failure *domain.ProgramFailure
		if errors.As(err, &failure) {
			result.Message = failure.Message
			return result, nil
		}
		return domain.CodeTestResult{}, err
	}

	if jsonEqual(actual, test.Expected) {
		result.Passed = true
		return result, nil
	}

	result.Message = "Результат не совпал"
	return result, nil
}

func jsonEqual(actual, expected string) bool {
	var left, right any
	if err := json.Unmarshal([]byte(strings.TrimSpace(actual)), &left); err != nil {
		return false
	}
	if err := json.Unmarshal([]byte(expected), &right); err != nil {
		return false
	}

	return reflect.DeepEqual(left, right)
}
