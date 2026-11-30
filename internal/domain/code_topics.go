package domain

// Code checks run one JavaScript function inside Node.
// Directions and focus topics outside that runtime stay out of code generation.
var blockedCodeFocusTopics = map[string]struct{}{
	"Модули":            {},
	"Сборщик мусора":    {},
	"Области видимости": {},
}

func SupportsCodeChecks(direction string) bool {
	return direction == "JavaScript"
}

func SupportsCodeFocusTopic(topic string) bool {
	_, blocked := blockedCodeFocusTopics[topic]
	return !blocked
}

func CodeCheckScope(topics []string, groups []FocusTopicGroup) ([]string, []FocusTopicGroup, error) {
	runnable := make([]string, 0, 1)
	for _, topic := range topics {
		if SupportsCodeChecks(topic) {
			runnable = append(runnable, topic)
		}
	}
	if len(runnable) == 0 {
		return nil, nil, &ValidationError{
			Field:   "topics",
			Message: "code tasks can only be checked for JavaScript",
		}
	}

	focus := make([]FocusTopicGroup, 0, len(groups))
	for _, group := range groups {
		if !SupportsCodeChecks(group.Direction) {
			continue
		}

		selected := make([]string, 0, len(group.Topics))
		for _, topic := range group.Topics {
			if SupportsCodeFocusTopic(topic) {
				selected = append(selected, topic)
			}
		}
		if len(group.Topics) > 0 && len(selected) == 0 {
			return nil, nil, &ValidationError{
				Field:   "focusTopics.topics",
				Message: "selected topics cannot be checked with code tests",
			}
		}
		if len(selected) > 0 {
			focus = append(focus, FocusTopicGroup{
				Direction: group.Direction,
				Topics:    selected,
			})
		}
	}

	return runnable, focus, nil
}
