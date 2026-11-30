package domain

import (
	"fmt"
	"strings"
)

type Level string

const (
	LevelJunior Level = "junior"
	LevelMiddle Level = "middle"
	LevelSenior Level = "senior"
)

func (l Level) IsValid() bool {
	switch l {
	case LevelJunior, LevelMiddle, LevelSenior:
		return true
	default:
		return false
	}
}

func (l Level) DisplayName() string {
	switch l {
	case LevelJunior:
		return "Junior"
	case LevelMiddle:
		return "Middle"
	case LevelSenior:
		return "Senior"
	default:
		return string(l)
	}
}

type ResponseFormat string

const (
	ResponseFormatText  ResponseFormat = "text"
	ResponseFormatVoice ResponseFormat = "voice"
)

func (f ResponseFormat) IsValid() bool {
	switch f {
	case ResponseFormatText, ResponseFormatVoice:
		return true
	default:
		return false
	}
}

type TrainingPart struct {
	Enabled bool
	Count   int
}

type HintsConfig struct {
	Enabled bool
	PerTask int
}

type TrainingConfig struct {
	Theory          TrainingPart
	Code            TrainingPart
	Hints           HintsConfig
	AttemptsPerTask int
}

const maxFocusTopicsPerDirection = 12

// FocusTopicGroup — темы, выбранные внутри одного направления.
type FocusTopicGroup struct {
	Direction string
	Topics    []string
}

type CreateQuestionnaireInput struct {
	Topics         []string
	FocusTopics    []FocusTopicGroup
	Vacancy        string
	Level          Level
	ResponseFormat ResponseFormat
	Config         TrainingConfig
}

type TheoryGenerationInput struct {
	Topics      []string
	FocusTopics []FocusTopicGroup
	Vacancy     string
	Level       Level
	Count       int
}

type CodeGenerationInput struct {
	Topics       []string
	FocusTopics  []FocusTopicGroup
	Vacancy      string
	Level        Level
	Count        int
	HintsPerTask int
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func (i CreateQuestionnaireInput) Validate() error {
	if len(i.Topics) == 0 || len(i.Topics) > 3 {
		return &ValidationError{
			Field:   "topics",
			Message: "must contain from 1 to 3 topics",
		}
	}

	selectedTopics := make(map[string]struct{}, len(i.Topics))
	for _, topic := range i.Topics {
		trimmed := strings.TrimSpace(topic)
		if trimmed == "" {
			return &ValidationError{
				Field:   "topics",
				Message: "must not contain empty values",
			}
		}
		selectedTopics[trimmed] = struct{}{}
	}

	if err := validateFocusTopics(i.FocusTopics, selectedTopics); err != nil {
		return err
	}

	if !i.Level.IsValid() {
		return &ValidationError{
			Field:   "level",
			Message: "must be one of junior, middle or senior",
		}
	}

	if !i.ResponseFormat.IsValid() {
		return &ValidationError{
			Field:   "responseFormat",
			Message: "must be one of text or voice",
		}
	}

	if i.Config.Theory.Count < 0 {
		return &ValidationError{
			Field:   "trainingConfig.theory.count",
			Message: "must not be negative",
		}
	}

	if i.Config.Code.Count < 0 {
		return &ValidationError{
			Field:   "trainingConfig.code.count",
			Message: "must not be negative",
		}
	}

	if i.Config.Theory.Enabled && i.Config.Theory.Count > 20 {
		return &ValidationError{
			Field:   "trainingConfig.theory.count",
			Message: "must not be greater than 20",
		}
	}

	if i.Config.Code.Enabled && i.Config.Code.Count > 10 {
		return &ValidationError{
			Field:   "trainingConfig.code.count",
			Message: "must not be greater than 10",
		}
	}

	if !TrainingRequested(i.Config.Theory) && !TrainingRequested(i.Config.Code) {
		return &ValidationError{
			Field:   "trainingConfig",
			Message: "at least one question or code task must be requested",
		}
	}

	if i.Config.Hints.Enabled && (i.Config.Hints.PerTask < 1 || i.Config.Hints.PerTask > 3) {
		return &ValidationError{
			Field:   "trainingConfig.hints.perTask",
			Message: "must be between 1 and 3",
		}
	}

	if i.Config.AttemptsPerTask < 1 || i.Config.AttemptsPerTask > 5 {
		return &ValidationError{
			Field:   "trainingConfig.attemptsPerTask",
			Message: "must be between 1 and 5",
		}
	}

	return nil
}

func TrainingRequested(part TrainingPart) bool {
	return part.Enabled && part.Count > 0
}

func validateFocusTopics(groups []FocusTopicGroup, selectedTopics map[string]struct{}) error {
	if len(groups) > len(selectedTopics) {
		return &ValidationError{
			Field:   "focusTopics",
			Message: "must not contain more groups than selected topics",
		}
	}

	seenDirections := make(map[string]struct{}, len(groups))
	for _, group := range groups {
		direction := strings.TrimSpace(group.Direction)
		if direction == "" {
			return &ValidationError{
				Field:   "focusTopics.direction",
				Message: "must not be empty",
			}
		}
		if _, ok := selectedTopics[direction]; !ok {
			return &ValidationError{
				Field:   "focusTopics.direction",
				Message: "must be one of the selected topics",
			}
		}
		if _, ok := seenDirections[direction]; ok {
			return &ValidationError{
				Field:   "focusTopics.direction",
				Message: "must not contain duplicates",
			}
		}
		seenDirections[direction] = struct{}{}

		if len(group.Topics) == 0 || len(group.Topics) > maxFocusTopicsPerDirection {
			return &ValidationError{
				Field:   "focusTopics.topics",
				Message: "must contain from 1 to 12 topics",
			}
		}

		seenTopics := make(map[string]struct{}, len(group.Topics))
		for _, topic := range group.Topics {
			name := strings.TrimSpace(topic)
			if name == "" {
				return &ValidationError{
					Field:   "focusTopics.topics",
					Message: "must not contain empty values",
				}
			}
			if _, ok := seenTopics[name]; ok {
				return &ValidationError{
					Field:   "focusTopics.topics",
					Message: "must not contain duplicates",
				}
			}
			seenTopics[name] = struct{}{}
		}
	}

	return nil
}

type Answer struct {
	ID          string
	Text        string
	Explanation string
}

type Question struct {
	ID              int
	Type            string
	Prompt          string
	Answers         []Answer
	CorrectAnswerID string
	Explanation     string
}

type CodeExample struct {
	Input  string
	Output string
}

type CodeTest struct {
	ID    string
	Title string
}

type CodeSolution struct {
	Code        string
	Explanation string
}

type CodeTask struct {
	ID            int
	Type          string
	Title         string
	Description   string
	Language      string
	EntryFunction string
	FileName      string
	StarterCode   string
	Examples      []CodeExample
	Tests         []CodeTest
	TestSource    string
	Hints         []string
	Solution      CodeSolution
}

type Questionnaire struct {
	ID              string
	Topic           string
	Topics          []string
	Level           string
	ResponseFormat  ResponseFormat
	AttemptsPerTask int
	Hints           HintsConfig
	Questions       []Question
	CodeTasks       []CodeTask
}
