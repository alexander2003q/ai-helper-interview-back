package yandex

import (
	"fmt"
	"strings"

	"ai-helper-interview/backend/internal/domain"
)

const theorySystemPrompt = `Ты составляешь теоретические вопросы технического интервью на русском языке.
У каждого вопроса ровно четыре варианта с id a, b, c и d и один правильный ответ.
explanation объясняет, почему верный ответ верен.
У каждого неверного варианта explanation объясняет, почему он неверен.
У верного варианта explanation оставь пустым.
Вопросы разные и соответствуют направлениям, темам направлений, описанию вакансии и уровню.
Если у направления перечислены темы, вопросы по нему проверяют только эти темы.
Направление без списка тем покрывай целиком.
Не пиши задачи с кодом и не добавляй текст вне JSON.`

func theoryMessages(input domain.TheoryGenerationInput) []chatMessage {
	return []chatMessage{
		{Role: "system", Content: theorySystemPrompt},
		{Role: "user", Content: userPrompt(input)},
	}
}

func userPrompt(input domain.TheoryGenerationInput) string {
	vacancy := strings.TrimSpace(input.Vacancy)
	if vacancy == "" {
		vacancy = "не указано"
	}

	return fmt.Sprintf(
		"Составь %d теоретических вопросов.\nНаправления: %s.\n%s\nУровень: %s.\nОписание вакансии: %s.\nЯзык вопросов и ответов: русский.",
		input.Count,
		strings.Join(input.Topics, ", "),
		focusTopicsPrompt(input.Topics, input.FocusTopics),
		input.Level.DisplayName(),
		vacancy,
	)
}

func focusTopicsPrompt(directions []string, groups []domain.FocusTopicGroup) string {
	if len(groups) == 0 {
		return "Темы направлений не выбраны: покрой каждое направление целиком."
	}

	covered := make(map[string]struct{}, len(groups))
	var builder strings.Builder
	builder.WriteString("Темы направлений, по которым нужно составить вопросы:\n")
	for _, group := range groups {
		covered[group.Direction] = struct{}{}
		builder.WriteString("- ")
		builder.WriteString(group.Direction)
		builder.WriteString(": ")
		builder.WriteString(strings.Join(group.Topics, ", "))
		builder.WriteString(".\n")
	}

	var open []string
	for _, direction := range directions {
		if _, ok := covered[direction]; !ok {
			open = append(open, direction)
		}
	}
	if len(open) > 0 {
		builder.WriteString("Для направлений ")
		builder.WriteString(strings.Join(open, ", "))
		builder.WriteString(" темы не выбраны: покрой их целиком.\n")
	}
	builder.WriteString("Вопрос по направлению с перечисленными темами относится к одной из этих тем. Не выходи за список тем этого направления.")

	return builder.String()
}
