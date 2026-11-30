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
	return &CodeTaskGenerator{
		client:  NewClient(cfg),
		timeout: cfg.Timeout,
	}
}

func (g *CodeTaskGenerator) Generate(
	ctx context.Context,
	input domain.CodeGenerationInput,
) ([]domain.CodeTask, error) {
	ctx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()

	messages := codeMessages(input)
	schema := codeTasksSchema(input.Count, input.HintsPerTask)
	var lastErr error

	for attempt := 1; attempt <= generationAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, generationError(err)
		}

		content, err := g.client.Complete(
			ctx,
			messages,
			codeCompletionTokens(input.Count),
			codeSchemaName,
			schema,
		)
		if err != nil {
			if !isRetryable(err) {
				return nil, generationError(err)
			}
			lastErr = err
			continue
		}

		tasks, err := parseCodeTasks(content, input.Count, input.HintsPerTask)
		if err == nil {
			return tasks, nil
		}
		lastErr = err
	}

	return nil, generationError(lastErr)
}
