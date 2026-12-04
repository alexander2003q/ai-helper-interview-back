package yandex

import (
	"context"
	"time"

	"ai-helper-interview/backend/internal/config"
	"ai-helper-interview/backend/internal/domain"
)

type CodeTaskGenerator struct {
	client  *Client
	timeout time.Duration
}

func NewCodeTaskGenerator(cfg config.YandexConfig) *CodeTaskGenerator {
	configured := cfg.Timeout
	cfg.Timeout = codeRequestTimeout(10, configured)

	return &CodeTaskGenerator{
		client:  NewClient(cfg),
		timeout: configured,
	}
}

func (g *CodeTaskGenerator) Generate(
	ctx context.Context,
	input domain.CodeGenerationInput,
) ([]domain.CodeTask, error) {
	if err := ctx.Err(); err != nil {
		return nil, generationError(err)
	}

	ctx, cancel := context.WithTimeout(ctx, codeRequestTimeout(input.Count, g.timeout))
	defer cancel()

	content, err := g.client.Complete(
		ctx,
		codeMessages(input),
		codeCompletionTokens(input.Count),
		codeSchemaName,
		codeTasksSchema(input.Count, input.HintsPerTask),
	)
	if err != nil {
		return nil, generationError(err)
	}

	tasks, err := parseCodeTasks(content, input.Count, input.HintsPerTask)
	if err != nil {
		return nil, generationError(err)
	}

	return tasks, nil
}

func codeRequestTimeout(taskCount int, configured time.Duration) time.Duration {
	if taskCount < 1 {
		taskCount = 1
	}

	needed := time.Duration(taskCount) * 4 * time.Minute
	if configured > needed {
		return configured
	}

	return needed
}
