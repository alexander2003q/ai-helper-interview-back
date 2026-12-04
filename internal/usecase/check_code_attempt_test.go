package usecase

import (
	"context"
	"testing"
	"time"

	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/ports"
)

func TestCheckCodeAttemptUsesSuiteReport(t *testing.T) {
	t.Parallel()

	sessions := &memorySessions{sessions: map[string]domain.TrainingSession{}}
	task := domain.CodeTask{
		ID:            1,
		Language:      "javascript",
		EntryFunction: "sum",
		Tests: []domain.CodeTest{
			{ID: "sum", Title: "Сумма"},
		},
		Solution: domain.CodeSolution{Code: "reduce с аккумулятором 0", Explanation: "складывает"},
	}
	if err := sessions.Save(context.Background(), domain.TrainingSession{
		ID:              "questionnaire-1",
		ExpiresAt:       time.Now().Add(time.Hour),
		AttemptsPerTask: 2,
		CodeTasks:       map[int]domain.SessionCodeTask{1: {Task: task}},
	}); err != nil {
		t.Fatalf("save session: %v", err)
	}

	uc := NewCheckCodeAttempt(sessions, scriptedExecutor{results: []domain.CodeTestResult{{
		ID: "sum", Title: "Сумма", Passed: true,
	}}})
	attempt, err := uc.Execute(context.Background(), CheckCodeInput{
		QuestionnaireID: "questionnaire-1",
		TaskID:          1,
		Code:            "export function sum(numbers) { return 3 }",
	})
	if err != nil {
		t.Fatalf("check code: %v", err)
	}
	if !attempt.Passed || attempt.Solution == nil || attempt.AttemptsLeft != 1 {
		t.Fatalf("unexpected attempt: %+v", attempt)
	}

	if err := sessions.Save(context.Background(), domain.TrainingSession{
		ID:              "questionnaire-2",
		ExpiresAt:       time.Now().Add(time.Hour),
		AttemptsPerTask: 2,
		CodeTasks:       map[int]domain.SessionCodeTask{1: {Task: task}},
	}); err != nil {
		t.Fatalf("save second session: %v", err)
	}

	failed, err := NewCheckCodeAttempt(sessions, scriptedExecutor{results: []domain.CodeTestResult{{
		ID: "sum", Title: "Сумма", Message: "Проверка не пройдена",
	}}}).Execute(context.Background(), CheckCodeInput{
		QuestionnaireID: "questionnaire-2",
		TaskID:          1,
		Code:            "export function sum(numbers) { return 0 }",
	})
	if err != nil {
		t.Fatalf("check wrong code: %v", err)
	}
	if failed.Passed || failed.Solution != nil || failed.Results[0].Message != "Проверка не пройдена" {
		t.Fatalf("expected a failed check without the solution, got %+v", failed)
	}
}

type memorySessions struct {
	sessions map[string]domain.TrainingSession
}

func (s *memorySessions) Save(_ context.Context, session domain.TrainingSession) error {
	s.sessions[session.ID] = session
	return nil
}

func (s *memorySessions) Load(_ context.Context, id string) (domain.TrainingSession, error) {
	session, ok := s.sessions[id]
	if !ok {
		return domain.TrainingSession{}, domain.ErrSessionNotFound
	}
	return session, nil
}

func (s *memorySessions) FinishGeneration(context.Context, string, domain.Questionnaire, bool) error {
	return nil
}

type scriptedExecutor struct {
	results []domain.CodeTestResult
}

func (e scriptedExecutor) Execute(
	context.Context,
	domain.CodeTask,
	string,
) ([]domain.CodeTestResult, error) {
	return e.results, nil
}

var _ ports.TrainingSessionStore = (*memorySessions)(nil)
