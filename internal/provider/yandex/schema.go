package yandex

import "encoding/json"

const (
	theorySchemaName = "theory_questions"
	codeSchemaName   = "code_tasks"
)

func theoryQuestionsSchema(count int) json.RawMessage {
	answer := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"id", "text", "explanation"},
		"properties": map[string]any{
			"id": map[string]any{
				"type": "string",
				"enum": []string{"a", "b", "c", "d"},
			},
			"text":        map[string]any{"type": "string"},
			"explanation": map[string]any{"type": "string"},
		},
	}

	question := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"prompt", "answers", "correctAnswerId", "explanation"},
		"properties": map[string]any{
			"prompt":      map[string]any{"type": "string"},
			"explanation": map[string]any{"type": "string"},
			"correctAnswerId": map[string]any{
				"type": "string",
				"enum": []string{"a", "b", "c", "d"},
			},
			"answers": map[string]any{
				"type":     "array",
				"minItems": 4,
				"maxItems": 4,
				"items":    answer,
			},
		},
	}

	schema := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"questions"},
		"properties": map[string]any{
			"questions": map[string]any{
				"type":     "array",
				"minItems": count,
				"maxItems": count,
				"items":    question,
			},
		},
	}

	return mustJSON(schema)
}

func codeTasksSchema(count, hintsPerTask int) json.RawMessage {
	example := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"input", "output"},
		"properties": map[string]any{
			"input":  plainString(),
			"output": plainString(),
		},
	}
	task := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required": []string{
			"title",
			"description",
			"entryFunction",
			"starterCode",
			"examples",
			"testSource",
			"hints",
			"approach",
			"explanation",
		},
		"properties": map[string]any{
			"title":         plainString(),
			"description":   plainString(),
			"entryFunction": plainString(),
			"starterCode":   plainString(),
			"approach":      plainString(),
			"explanation":   plainString(),
			"examples": map[string]any{
				"type":     "array",
				"minItems": 1,
				"maxItems": 1,
				"items":    example,
			},
			"testSource": plainString(),
			"hints": map[string]any{
				"type":     "array",
				"minItems": hintsPerTask,
				"maxItems": hintsPerTask,
				"items":    plainString(),
			},
		},
	}
	schema := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"tasks"},
		"properties": map[string]any{
			"tasks": map[string]any{
				"type":     "array",
				"minItems": count,
				"maxItems": count,
				"items":    task,
			},
		},
	}

	return mustJSON(schema)
}

func plainString() map[string]any {
	return map[string]any{"type": "string"}
}

func mustJSON(value any) json.RawMessage {
	encoded, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}

	return encoded
}
