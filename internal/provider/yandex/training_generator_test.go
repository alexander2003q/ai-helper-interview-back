package yandex

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"ai-helper-interview/backend/internal/config"
	"ai-helper-interview/backend/internal/domain"
)

func TestGenerateTrainingUsesOneRequest(t *testing.T) {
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
		if request.ResponseFormat.JSONSchema.Name != trainingSchemaName {
			t.Errorf("unexpected schema %s", request.ResponseFormat.JSONSchema.Name)
		}
		if request.MaxTokens != 4700 {
			t.Errorf("unexpected token budget %d", request.MaxTokens)
		}

		writeCompletion(w, combinedTrainingJSON())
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
	if requests.Load() != 1 || len(questions) != 1 || len(tasks) != 1 {
		t.Fatalf("requests=%d questions=%d tasks=%d", requests.Load(), len(questions), len(tasks))
	}
}

func combinedTrainingJSON() string {
	var questions struct {
		Questions json.RawMessage `json:"questions"`
	}
	var tasks struct {
		Tasks json.RawMessage `json:"tasks"`
	}
	if err := json.Unmarshal([]byte(validQuestionsJSON(1)), &questions); err != nil {
		panic(err)
	}
	if err := json.Unmarshal([]byte(validCodeTasksJSON(0)), &tasks); err != nil {
		panic(err)
	}

	body, err := json.Marshal(map[string]json.RawMessage{
		"questions": questions.Questions,
		"tasks":     tasks.Tasks,
	})
	if err != nil {
		panic(err)
	}

	return string(body)
}
