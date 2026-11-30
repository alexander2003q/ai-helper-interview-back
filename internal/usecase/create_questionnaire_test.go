package usecase

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/provider/memory"
)

func TestExecuteReturnsBeforeGenerationFinishes(t *testing.T) {
	sessions := memory.NewSessionStore()
	blocker := &blockingGenerator{
		started: make(chan struct{}),
		release: make(chan struct{}),
		next:    memory.NewTrainingGenerator(),
	}
	create := NewCreateQuestionnaire(blocker, sessions, slog.New(slog.NewTextHandler(io.Discard, nil)))

	generation, err := create.Execute(context.Background(), domain.CreateQuestionnaireInput{
		Topics:         []string{"JavaScript"},
		Level:          domain.LevelMiddle,
		ResponseFormat: domain.ResponseFormatText,
		Config: domain.TrainingConfig{
			Theory:          domain.TrainingPart{Enabled: true, Count: 1},
			Code:            domain.TrainingPart{Enabled: true, Count: 1},
			AttemptsPerTask: 1,
		},
	})
	if err != nil {
		t.Fatalf("create questionnaire: %v", err)
	}
	if generation.Status != domain.GenerationPending || generation.Questionnaire != nil {
		t.Fatalf("expected a pending receipt, got %+v", generation)
	}

	select {
	case <-blocker.started:
	case <-time.After(time.Second):
		t.Fatal("generation did not start")
	}

	current, err := create.Get(context.Background(), generation.ID)
	if err != nil {
		t.Fatalf("read questionnaire: %v", err)
	}
	if current.Status != domain.GenerationPending {
		t.Fatalf("expected pending status, got %s", current.Status)
	}

	close(blocker.release)

	deadline := time.Now().Add(2 * time.Second)
	for {
		current, err = create.Get(context.Background(), generation.ID)
		if err != nil {
			t.Fatalf("read questionnaire: %v", err)
		}
		if current.Status == domain.GenerationReady {
			break
		}
		if current.Status == domain.GenerationFailed || time.Now().After(deadline) {
			t.Fatalf("generation finished as %s", current.Status)
		}
		time.Sleep(5 * time.Millisecond)
	}

	if current.Questionnaire == nil || len(current.Questionnaire.Questions) != 1 || len(current.Questionnaire.CodeTasks) != 1 {
		t.Fatalf("unexpected questionnaire: %+v", current.Questionnaire)
	}
}

type blockingGenerator struct {
	started chan struct{}
	release chan struct{}
	next    *memory.TrainingGenerator
}

func (g *blockingGenerator) Generate(
	ctx context.Context,
	input domain.CreateQuestionnaireInput,
) ([]domain.Question, []domain.CodeTask, error) {
	close(g.started)
	select {
	case <-g.release:
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}

	return g.next.Generate(ctx, input)
}
