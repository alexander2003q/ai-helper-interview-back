package yandex

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ai-helper-interview/backend/internal/config"
	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/ports"
)

func TestGenerateCodeTasks(t *testing.T) {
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
		if request.ResponseFormat.JSONSchema.Name != codeSchemaName || request.MaxTokens != 8000 {
			t.Errorf("unexpected generation options: %+v", request.ResponseFormat)
		}

		foundTopic := false
		for _, message := range request.Messages {
			if message.Role == "user" &&
				strings.Contains(message.Content, "JavaScript") &&
				strings.Contains(message.Content, "Массивы") &&
				strings.Contains(message.Content, "ровно 2 подсказки") {
				foundTopic = true
			}
		}
		if !foundTopic {
			t.Errorf("prompt does not contain the code task settings: %+v", request.Messages)
		}

		writeCompletion(w, validCodeTasksJSON(2))
	}))
	t.Cleanup(server.Close)

	tasks, err := newTestCodeGenerator(server.URL).Generate(context.Background(), domain.CodeGenerationInput{
		Topics: []string{"JavaScript"},
		FocusTopics: []domain.FocusTopicGroup{{
			Direction: "JavaScript",
			Topics:    []string{"Массивы"},
		}},
		Level:        domain.LevelMiddle,
		Count:        1,
		HintsPerTask: 2,
	})
	if err != nil {
		t.Fatalf("generate code tasks: %v", err)
	}
	if requests.Load() != 1 || len(tasks) != 1 || tasks[0].Solution.Code == "" {
		t.Fatalf("requests=%d tasks=%+v", requests.Load(), tasks)
	}
}

func TestCodeBudgetGrowsWithTaskCount(t *testing.T) {
	t.Parallel()

	if codeCompletionTokens(1) != 8000 || codeCompletionTokens(2) != 16000 || codeCompletionTokens(10) != 30000 {
		t.Fatalf("token budget: 1=%d 2=%d 10=%d", codeCompletionTokens(1), codeCompletionTokens(2), codeCompletionTokens(10))
	}
	if codeRequestTimeout(1, 0) != 4*time.Minute || codeRequestTimeout(2, 0) != 8*time.Minute || codeRequestTimeout(10, 0) != 40*time.Minute {
		t.Fatalf("timeout: 1=%s 2=%s 10=%s", codeRequestTimeout(1, 0), codeRequestTimeout(2, 0), codeRequestTimeout(10, 0))
	}
}

func TestCodePromptChecksOnlyTheSelectedSkill(t *testing.T) {
	t.Parallel()

	prompt := codeUserPrompt(domain.CodeGenerationInput{
		Topics: []string{"JavaScript"},
		FocusTopics: []domain.FocusTopicGroup{{
			Direction: "JavaScript",
			Topics:    []string{"Массивы", "Неизвестная тема"},
		}},
		Level:   domain.LevelMiddle,
		Vacancy: "каталог товаров",
		Count:   1,
	})

	if !strings.Contains(prompt, "каталог товаров") || !strings.Contains(prompt, "Middle") {
		t.Fatalf("prompt drops the vacancy or level: %s", prompt)
	}
	if !strings.Contains(prompt, "Массивы: Сравни состав") {
		t.Fatalf("prompt misses the check for the selected topic: %s", prompt)
	}
	if !strings.Contains(prompt, "Неизвестная тема: Отдельного приёма нет") {
		t.Fatalf("prompt misses the fallback for an unknown topic: %s", prompt)
	}
	if strings.Contains(prompt, "уже выполненный промис") {
		t.Fatalf("prompt includes a check for a topic the user did not select: %s", prompt)
	}
	if !strings.Contains(codeSystemPrompt, "не используя этот механизм") || !strings.Contains(codeSystemPrompt, "5 или 6") {
		t.Fatal("system prompt does not require mechanism checks")
	}
	if !strings.Contains(codeSystemPrompt, "Тест не проверяет вход, о котором в description ничего не сказано.") {
		t.Fatal("system prompt allows a test for a case missing from the task text")
	}
}

func TestCodePromptIncludesTheCheckCatalogWithoutFocus(t *testing.T) {
	t.Parallel()

	prompt := codeUserPrompt(domain.CodeGenerationInput{
		Topics: []string{"JavaScript"},
		Level:  domain.LevelJunior,
		Count:  1,
	})

	for _, topic := range []string{"Замыкания", "Промисы", "Массивы", "Event loop"} {
		if !strings.Contains(prompt, topic+":") {
			t.Fatalf("catalog misses %s: %s", topic, prompt)
		}
	}
}

func TestGenerateCodeTasksDoesNotRetryInvalidApproach(t *testing.T) {
	t.Parallel()

	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		writeCompletion(w, `{"tasks":[]}`)
	}))
	t.Cleanup(server.Close)

	_, err := newTestCodeGenerator(server.URL).Generate(context.Background(), domain.CodeGenerationInput{
		Topics: []string{"JavaScript"},
		Level:  domain.LevelJunior,
		Count:  1,
	})
	if !errors.Is(err, ports.ErrQuestionGeneration) {
		t.Fatalf("expected generation error, got %v", err)
	}
	if requests.Load() != 1 {
		t.Fatalf("invalid response was retried %d times", requests.Load())
	}
}

func TestGenerateCodeTasksPreservesCallerCancellation(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Errorf("request was sent after cancellation")
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := newTestCodeGenerator(server.URL).Generate(ctx, domain.CodeGenerationInput{
		Topics: []string{"JavaScript"},
		Level:  domain.LevelMiddle,
		Count:  1,
	})
	if !errors.Is(err, context.Canceled) || errors.Is(err, ports.ErrQuestionGeneration) {
		t.Fatalf("expected caller cancellation, got %v", err)
	}
}

func newTestCodeGenerator(baseURL string) *CodeTaskGenerator {
	return NewCodeTaskGenerator(config.YandexConfig{
		APIKey:   "test-key",
		FolderID: "folder",
		Model:    "yandexgpt",
		BaseURL:  baseURL,
		Timeout:  2 * time.Second,
	})
}
