package codelang

import (
	"strings"
	"testing"
)

func TestSkillChecksKeepsOnlySelectedTopics(t *testing.T) {
	t.Parallel()

	language := Language{
		Unknown: "Отдельного приёма нет",
		Topics: []TopicCheck{
			{Topic: "Массивы", Check: "Сравни состав"},
			{Topic: "Промисы", Check: "уже выполненный промис"},
		},
	}

	selected := language.SkillChecks([]string{"Массивы", "Неизвестная тема"})
	if !strings.Contains(selected, "Массивы: Сравни состав") || !strings.Contains(selected, "Неизвестная тема: Отдельного приёма нет") {
		t.Fatalf("selected checks: %s", selected)
	}
	if strings.Contains(selected, "уже выполненный промис") {
		t.Fatalf("unselected topic leaked: %s", selected)
	}

	catalog := language.SkillChecks(nil)
	if !strings.Contains(catalog, "Массивы:") || !strings.Contains(catalog, "Промисы:") {
		t.Fatalf("catalog: %s", catalog)
	}
}
