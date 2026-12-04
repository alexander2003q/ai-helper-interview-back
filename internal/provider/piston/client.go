package piston

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/ports"
)

const (
	runTimeoutMS = 10000
	runtimeTTL   = time.Minute
)

type Client struct {
	baseURL    string
	httpClient *http.Client

	mu       sync.Mutex
	loadedAt time.Time
	versions map[string]string
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}

	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: timeout},
		versions:   make(map[string]string),
	}
}

type runtimeInfo struct {
	Language string   `json:"language"`
	Version  string   `json:"version"`
	Aliases  []string `json:"aliases"`
}

type executeRequest struct {
	Language   string        `json:"language"`
	Version    string        `json:"version"`
	Files      []executeFile `json:"files"`
	Stdin      string        `json:"stdin"`
	RunTimeout int           `json:"run_timeout"`
}

type executeFile struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type executeResponse struct {
	Run     *stageResult `json:"run"`
	Compile *stageResult `json:"compile"`
}

type stageResult struct {
	Stdout string  `json:"stdout"`
	Stderr string  `json:"stderr"`
	Code   *int    `json:"code"`
	Signal *string `json:"signal"`
}

func (c *Client) Run(ctx context.Context, program Program) (string, error) {
	version, err := c.version(ctx, program.Language)
	if err != nil {
		return "", err
	}

	files := make([]executeFile, 0, len(program.Files))
	for _, file := range program.Files {
		files = append(files, executeFile{Name: file.Name, Content: file.Content})
	}

	var response executeResponse
	if err := c.post(ctx, "/api/v2/execute", executeRequest{
		Language:   program.Language,
		Version:    version,
		Files:      files,
		Stdin:      program.Stdin,
		RunTimeout: runTimeoutMS,
	}, &response); err != nil {
		return "", err
	}

	if message, failed := stageFailure(response.Compile, false); failed {
		return "", &domain.ProgramFailure{Message: message}
	}
	if response.Run == nil {
		return "", fmt.Errorf("%w: piston returned no run result", ports.ErrCodeExecution)
	}
	if message, failed := stageFailure(response.Run, true); failed {
		return "", &domain.ProgramFailure{Message: message}
	}

	return response.Run.Stdout, nil
}

func (c *Client) version(ctx context.Context, language string) (string, error) {
	c.mu.Lock()
	if version, ok := c.versions[language]; ok && time.Since(c.loadedAt) < runtimeTTL {
		c.mu.Unlock()
		return version, nil
	}
	c.mu.Unlock()

	var runtimes []runtimeInfo
	if err := c.get(ctx, "/api/v2/runtimes", &runtimes); err != nil {
		return "", err
	}

	versions := make(map[string]string, len(runtimes))
	for _, runtime := range runtimes {
		remember(versions, runtime.Language, runtime.Version)
		for _, alias := range runtime.Aliases {
			remember(versions, alias, runtime.Version)
		}
	}

	version, ok := versions[language]
	c.mu.Lock()
	c.versions = versions
	c.loadedAt = time.Now()
	c.mu.Unlock()
	if !ok {
		return "", fmt.Errorf("%w: runtime %s is not installed", ports.ErrCodeExecution, language)
	}

	return version, nil
}

func remember(versions map[string]string, language, version string) {
	if language == "" || version == "" {
		return
	}
	if _, exists := versions[language]; exists {
		return
	}
	versions[language] = version
}

func (c *Client) get(ctx context.Context, path string, dest any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ports.ErrCodeExecution, err)
	}

	return c.do(request, dest)
}

func (c *Client) post(ctx context.Context, path string, body any, dest any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("%w: %v", ports.ErrCodeExecution, err)
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+path,
		bytes.NewReader(payload),
	)
	if err != nil {
		return fmt.Errorf("%w: %v", ports.ErrCodeExecution, err)
	}
	request.Header.Set("Content-Type", "application/json")

	return c.do(request, dest)
}

func (c *Client) do(request *http.Request, dest any) error {
	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("%w: %v", ports.ErrCodeExecution, err)
	}
	defer response.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("%w: %v", ports.ErrCodeExecution, err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf(
			"%w: piston returned %d: %s",
			ports.ErrCodeExecution,
			response.StatusCode,
			strings.TrimSpace(string(payload)),
		)
	}
	if err := json.Unmarshal(payload, dest); err != nil {
		return fmt.Errorf("%w: %v", ports.ErrCodeExecution, err)
	}

	return nil
}

func stageFailure(stage *stageResult, required bool) (string, bool) {
	if stage == nil {
		if required {
			return "Код завершился с ошибкой", true
		}
		return "", false
	}
	if stage.Signal != nil && strings.TrimSpace(*stage.Signal) != "" {
		return "Превышено время выполнения", true
	}
	if stage.Code == nil {
		if required {
			return programMessage(stage), true
		}
		return "", false
	}
	if *stage.Code != 0 {
		return programMessage(stage), true
	}

	return "", false
}

func programMessage(stage *stageResult) string {
	text := strings.TrimSpace(stage.Stderr)
	if text == "" {
		text = strings.TrimSpace(stage.Stdout)
	}
	if text == "" {
		return "Код завершился с ошибкой"
	}

	line := strings.Split(text, "\n")[0]
	const maxLen = 180
	if len(line) > maxLen {
		return line[:maxLen]
	}

	return line
}
