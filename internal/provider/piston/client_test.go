package piston

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/ports"
)

func TestClientRunsProgram(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/runtimes":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"language": "javascript", "version": "20.11.1", "aliases": []string{"js"}},
			})
		case "/api/v2/execute":
			var request executeRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode request: %v", err)
			}
			if request.Language != "javascript" || request.Version != "20.11.1" || request.Stdin != "[1]" {
				t.Errorf("unexpected execute request: %+v", request)
			}
			if len(request.Files) != 2 || request.Files[1].Content != "function uniqueValues(items){return items}" {
				t.Errorf("user file was not forwarded: %+v", request.Files)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"run": map[string]any{"stdout": "[1]", "stderr": "", "code": 0, "signal": nil},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	client := NewClient(server.URL, time.Second)
	stdout, err := client.Run(context.Background(), Program{
		Language: "javascript",
		Stdin:    "[1]",
		Files: []File{
			{Name: "runner.js", Content: "runner"},
			{Name: "solution.js", Content: "function uniqueValues(items){return items}"},
		},
	})
	if err != nil {
		t.Fatalf("run program: %v", err)
	}
	if stdout != "[1]" {
		t.Fatalf("unexpected stdout %q", stdout)
	}
}

func TestClientReportsProgramFailure(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v2/runtimes" {
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"language": "javascript", "version": "20.11.1"},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"run": map[string]any{"stdout": "", "stderr": "SyntaxError: unexpected token\n at runner.js", "code": 1},
		})
	}))
	t.Cleanup(server.Close)

	_, err := NewClient(server.URL, time.Second).Run(context.Background(), Program{Language: "javascript"})
	var failure *domain.ProgramFailure
	if !errors.As(err, &failure) || !strings.Contains(failure.Message, "SyntaxError") {
		t.Fatalf("expected program failure, got %v", err)
	}
}

func TestClientReportsMissingRuntime(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{})
	}))
	t.Cleanup(server.Close)

	_, err := NewClient(server.URL, time.Second).Run(context.Background(), Program{Language: "python"})
	if !errors.Is(err, ports.ErrCodeExecution) {
		t.Fatalf("expected execution error, got %v", err)
	}
}
