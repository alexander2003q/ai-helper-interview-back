package usecase

import (
	"context"
	"testing"
	"time"

	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/ports"
)

func TestCheckCodeAttemptComparesJSON(t *testing.T) {
	t.Parallel()

	sessions := &memorySessions{sessions: map[string]domain.TrainingSession{}}
	task := domain.CodeTask{
		ID:            1,
		Language:      "javascript",
		EntryFunction: "sum",
		Tests: []domain.CodeTest{
			{ID: "sum", Title: "Сумма", Input: `[1, 2]`, Expected: `3`},
		},
		Solution: domain.CodeSolution{Code: "return numbers.reduce((a, b) => a + b, 0)", Explanation: "складывает"},
	}
	if err := sessions.Save(context.Background(), domain.TrainingSession{
		ID:              "questionnaire-1",
		ExpiresAt:       time.Now().Add(time.Hour),
		AttemptsPerTask: 2,
		CodeTasks:       map[int]domain.SessionCodeTask{1: {Task: task}},
	}); err != nil {
		t.Fatalf("save session: %v", err)
	}

	uc := NewCheckCodeAttempt(sessions, scriptedExecutor{stdout: "3"})
	attempt, err := uc.Execute(context.Background(), CheckCodeInput{
		QuestionnaireID: "questionnaire-1",
		TaskID:          1,
		Code:            "function sum(numbers) { return 3 }",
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

	failed, err := NewCheckCodeAttempt(sessions, scriptedExecutor{stdout: "0"}).Execute(context.Background(), CheckCodeInput{
		QuestionnaireID: "questionnaire-2",
		TaskID:          1,
		Code:            "function sum(numbers) { return 0 }",
	})
	if err != nil {
		t.Fatalf("check wrong code: %v", err)
	}
	if failed.Passed || failed.Solution != nil || failed.Results[0].Message != "Результат не совпал" {
		t.Fatalf("expected a mismatch without the solution, got %+v", failed)
	}
}

func TestJSONEqualIgnoresWhitespace(t *testing.T) {
	t.Parallel()

	if !jsonEqual(" [1, 2] ", `[1,2]`) {
		t.Fatal("expected equivalent JSON arrays to match")
	}
	if jsonEqual(`[1,2]`, `[2,1]`) {
		t.Fatal("array order must matter")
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

type scriptedExecutor struct {
	stdout string
}

func (e scriptedExecutor) Execute(
	context.Context,
	domain.CodeTask,
	string,
	domain.CodeTest,
) (string, error) {
	return e.stdout, nil
}

var _ ports.TrainingSessionStore = (*memorySessions)(nil)
