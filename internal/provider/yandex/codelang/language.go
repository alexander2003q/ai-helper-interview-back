// Package codelang stores the rules a code task generator needs for one language.
// A new language is a folder next to javascript with its own file format, runtime quirks, and topic checks.
package codelang

import "strings"

type TopicCheck struct {
	Topic string
	Check string
}

type Language struct {
	Name    string
	Format  string
	Quirks  string
	Topics  []TopicCheck
	Unknown string
}

func (l Language) SkillChecks(topics []string) string {
	known := make(map[string]string, len(l.Topics))
	for _, topic := range l.Topics {
		known[topic.Topic] = topic.Check
	}

	var builder strings.Builder
	if len(topics) == 0 {
		builder.WriteString("Темы не выбраны. Для известной темы проверка такая:\n")
		for _, topic := range l.Topics {
			writeCheck(&builder, topic.Topic, topic.Check)
		}
		builder.WriteString("Для темы вне этого списка назови механизм сам и отсей решение, которое даёт верный ответ, не используя его.")
		return builder.String()
	}

	builder.WriteString("Как проверить выбранные темы:\n")
	for _, topic := range topics {
		check, ok := known[topic]
		if !ok {
			check = l.unknownLine()
		}
		writeCheck(&builder, topic, check)
	}

	return strings.TrimRight(builder.String(), "\n")
}

func (l Language) unknownLine() string {
	if strings.TrimSpace(l.Unknown) != "" {
		return l.Unknown
	}

	return "Назови механизм этой темы и отсей решение, которое даёт верный ответ, не используя его."
}

func writeCheck(builder *strings.Builder, topic, check string) {
	builder.WriteString("- ")
	builder.WriteString(topic)
	builder.WriteString(": ")
	builder.WriteString(check)
	builder.WriteString("\n")
}
