package yandex

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ai-helper-interview/backend/internal/config"
	"ai-helper-interview/backend/internal/domain"
)

func TestGenerateTrainingUsesSeparateRequests(t *testing.T) {
	t.Parallel()

	var requests atomic.Int32
	var mu sync.Mutex
	budgets := map[string]int{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		var request chatRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		name := request.ResponseFormat.JSONSchema.Name
		mu.Lock()
		budgets[name] = request.MaxTokens
		mu.Unlock()

		switch name {
		case theorySchemaName:
			writeCompletion(w, validQuestionsJSON(1))
		case codeSchemaName:
			writeCompletion(w, validCodeTasksJSON(0))
		default:
			t.Errorf("unexpected schema %s", name)
			http.Error(w, "bad schema", http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)

	questions, tasks, err := NewTrainingGenerator(config.YandexConfig{
		APIKey:   "test-key",
		FolderID: "folder",
		Model:    "yandexgpt",
		BaseURL:  server.URL,
		Timeout:  2 * time.Second,
	}).Generate(context.Background(), domain.CreateQuestionnaireInput{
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
		t.Fatalf("generate training: %v", err)
	}
	if requests.Load() != 2 || len(questions) != 1 || len(tasks) != 1 {
		t.Fatalf("requests=%d questions=%d tasks=%d", requests.Load(), len(questions), len(tasks))
	}

	mu.Lock()
	defer mu.Unlock()
	if budgets[theorySchemaName] != 1200 || budgets[codeSchemaName] != 8000 {
		t.Fatalf("unexpected budgets: %+v", budgets)
	}
}

func TestGenerateTrainingSkipsDisabledCode(t *testing.T) {
	t.Parallel()

	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		var request chatRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if request.ResponseFormat.JSONSchema.Name != theorySchemaName {
			t.Errorf("unexpected schema %s", request.ResponseFormat.JSONSchema.Name)
		}

		writeCompletion(w, validQuestionsJSON(1))
	}))
	t.Cleanup(server.Close)

	questions, tasks, err := NewTrainingGenerator(config.YandexConfig{
		APIKey:   "test-key",
		FolderID: "folder",
		Model:    "yandexgpt",
		BaseURL:  server.URL,
		Timeout:  2 * time.Second,
	}).Generate(context.Background(), domain.CreateQuestionnaireInput{
		Topics:         []string{"React"},
		Level:          domain.LevelJunior,
		ResponseFormat: domain.ResponseFormatText,
		Config: domain.TrainingConfig{
			Theory:          domain.TrainingPart{Enabled: true, Count: 1},
			AttemptsPerTask: 1,
		},
	})
	if err != nil {
		t.Fatalf("generate training: %v", err)
	}
	if requests.Load() != 1 || len(questions) != 1 || len(tasks) != 0 {
		t.Fatalf("requests=%d questions=%d tasks=%d", requests.Load(), len(questions), len(tasks))
	}
}
