// Package yandex generates multiple-choice theory questions through
// Yandex AI Studio Chat Completions.
package yandex

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ai-helper-interview/backend/internal/config"
	"ai-helper-interview/backend/internal/domain"
	"ai-helper-interview/backend/internal/ports"
)

type TheoryQuestionGenerator struct {
	client  *Client
	timeout time.Duration
}

func NewTheoryQuestionGenerator(cfg config.YandexConfig) *TheoryQuestionGenerator {
	return &TheoryQuestionGenerator{
		client:  NewClient(cfg),
		timeout: cfg.Timeout,
	}
}

func (g *TheoryQuestionGenerator) Generate(
	ctx context.Context,
	input domain.TheoryGenerationInput,
) ([]domain.Question, error) {
	if err := ctx.Err(); err != nil {
		return nil, generationError(err)
	}

	ctx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()

	content, err := g.client.Complete(
		ctx,
		theoryMessages(input),
		completionTokens(input.Count),
		theorySchemaName,
		theoryQuestionsSchema(input.Count),
	)
	if err != nil {
		return nil, generationError(err)
	}

	questions, err := parseQuestions(content, input.Count)
	if err != nil {
		return nil, generationError(err)
	}

	return questions, nil
}

func generationError(err error) error {
	if err == nil {
		err = errors.New("question generation failed")
	}
	if errors.Is(err, context.Canceled) {
		return err
	}

	return fmt.Errorf("%w: %v", ports.ErrQuestionGeneration, err)
}
