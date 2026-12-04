package domain_test

import (
	"testing"

	"ai-helper-interview/backend/internal/domain"
)

func TestCodeCheckScopeKeepsJavaScript(t *testing.T) {
	t.Parallel()

	topics, focus, err := domain.CodeCheckScope(
		[]string{"React", "JavaScript"},
		[]domain.FocusTopicGroup{
			{Direction: "React", Topics: []string{"Хуки"}},
			{Direction: "JavaScript", Topics: []string{"Промисы", "Модули"}},
		},
	)
	if err != nil {
		t.Fatalf("scope: %v", err)
	}
	if len(topics) != 1 || topics[0] != "JavaScript" {
		t.Fatalf("unexpected topics: %+v", topics)
	}
	if len(focus) != 1 || len(focus[0].Topics) != 1 || focus[0].Topics[0] != "Промисы" {
		t.Fatalf("unexpected focus: %+v", focus)
	}
}

func TestCodeCheckScopeRejectsDirectionWithoutRuntime(t *testing.T) {
	t.Parallel()

	_, _, err := domain.CodeCheckScope([]string{"React"}, nil)
	validation, ok := err.(*domain.ValidationError)
	if !ok || validation.Field != "topics" {
		t.Fatalf("expected topics validation error, got %v", err)
	}
}

func TestCodeCheckScopeRejectsScopeTopic(t *testing.T) {
	t.Parallel()

	_, _, err := domain.CodeCheckScope(
		[]string{"JavaScript"},
		[]domain.FocusTopicGroup{{Direction: "JavaScript", Topics: []string{"Области видимости"}}},
	)
	validation, ok := err.(*domain.ValidationError)
	if !ok || validation.Field != "focusTopics.topics" {
		t.Fatalf("expected scope topic to be rejected, got %v", err)
	}
}

func TestCodeCheckScopeRejectsUntestableFocus(t *testing.T) {
	t.Parallel()

	_, _, err := domain.CodeCheckScope(
		[]string{"JavaScript"},
		[]domain.FocusTopicGroup{{Direction: "JavaScript", Topics: []string{"Сборщик мусора"}}},
	)
	validation, ok := err.(*domain.ValidationError)
	if !ok || validation.Field != "focusTopics.topics" {
		t.Fatalf("expected focus validation error, got %v", err)
	}
}
