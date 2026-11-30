package yandex

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"ai-helper-interview/backend/internal/domain"
)

const codeTaskType = "Микро-задача с кодом"

var (
	javascriptEntryName = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)
	testCallPattern     = regexp.MustCompile(`(?:^|[^.\w$])(?:test|it)\s*\(\s*(['"\x60])([^'"\x60\r\n]+)`)
)

type generatedCodeQuestionnaire struct {
	Tasks []generatedCodeTask `json:"tasks"`
}

type generatedCodeTask struct {
	Title         string                 `json:"title"`
	Description   string                 `json:"description"`
	EntryFunction string                 `json:"entryFunction"`
	StarterCode   string                 `json:"starterCode"`
	Examples      []generatedCodeExample `json:"examples"`
	Tests         []generatedCodeTest    `json:"tests"`
	TestSource    string                 `json:"testSource"`
	Hints         []string               `json:"hints"`
	Approach      string                 `json:"approach"`
	Explanation   string                 `json:"explanation"`
}

type generatedCodeExample struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

type generatedCodeTest struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func parseCodeTasks(raw string, count, hintsPerTask int) ([]domain.CodeTask, error) {
	decoder := json.NewDecoder(strings.NewReader(unwrapJSON(raw)))
	decoder.DisallowUnknownFields()

	var payload generatedCodeQuestionnaire
	if err := decoder.Decode(&payload); err != nil {
		return nil, fmt.Errorf("model response is not valid code task JSON: %w", err)
	}
	if decoder.More() {
		return nil, fmt.Errorf("model response contains extra JSON")
	}
	if len(payload.Tasks) != count {
		return nil, fmt.Errorf("expected %d code tasks, got %d", count, len(payload.Tasks))
	}

	tasks := make([]domain.CodeTask, 0, count)
	seenTitles := make(map[string]struct{}, count)
	seenEntries := make(map[string]struct{}, count)
	for index, task := range payload.Tasks {
		parsed, err := parseCodeTask(task, hintsPerTask)
		if err != nil {
			return nil, fmt.Errorf("code task %d: %w", index+1, err)
		}

		titleKey := strings.ToLower(parsed.Title)
		if _, exists := seenTitles[titleKey]; exists {
			return nil, fmt.Errorf("code task %d repeats an earlier title", index+1)
		}
		if _, exists := seenEntries[parsed.EntryFunction]; exists {
			return nil, fmt.Errorf("code task %d repeats function %s", index+1, parsed.EntryFunction)
		}
		seenTitles[titleKey] = struct{}{}
		seenEntries[parsed.EntryFunction] = struct{}{}
		tasks = append(tasks, parsed)
	}

	return tasks, nil
}

func parseCodeTask(task generatedCodeTask, hintsPerTask int) (domain.CodeTask, error) {
	title := strings.TrimSpace(task.Title)
	description := strings.TrimSpace(task.Description)
	entry := strings.TrimSpace(task.EntryFunction)
	starter := strings.TrimSpace(task.StarterCode)
	approach := strings.TrimSpace(task.Approach)
	explanation := strings.TrimSpace(task.Explanation)
	if title == "" || description == "" {
		return domain.CodeTask{}, fmt.Errorf("title or description is empty")
	}
	if !javascriptEntryName.MatchString(entry) {
		return domain.CodeTask{}, fmt.Errorf("entry function is invalid")
	}
	if !validStarter(starter, entry) {
		return domain.CodeTask{}, fmt.Errorf("starter code is not an empty function %s", entry)
	}
	if !validApproach(approach) {
		return domain.CodeTask{}, fmt.Errorf("approach must be a short hint without a complete function")
	}
	if utf8.RuneCountInString(explanation) < 20 || utf8.RuneCountInString(explanation) > 600 {
		return domain.CodeTask{}, fmt.Errorf("explanation length is invalid")
	}
	if len(task.Examples) != 1 {
		return domain.CodeTask{}, fmt.Errorf("expected 1 example, got %d", len(task.Examples))
	}
	if len(task.Tests) < 3 || len(task.Tests) > 4 {
		return domain.CodeTask{}, fmt.Errorf("expected 3 or 4 tests, got %d", len(task.Tests))
	}
	if len(task.Hints) != hintsPerTask {
		return domain.CodeTask{}, fmt.Errorf("expected %d hints, got %d", hintsPerTask, len(task.Hints))
	}

	exampleInput, err := jsonText(task.Examples[0].Input)
	if err != nil {
		return domain.CodeTask{}, fmt.Errorf("example input: %w", err)
	}
	exampleOutput, err := jsonText(task.Examples[0].Output)
	if err != nil {
		return domain.CodeTask{}, fmt.Errorf("example output: %w", err)
	}

	if err := validTestSource(task.TestSource, entry); err != nil {
		return domain.CodeTask{}, err
	}
	tests, err := alignTests(task.TestSource, task.Tests)
	if err != nil {
		return domain.CodeTask{}, err
	}

	hints := make([]string, 0, len(task.Hints))
	for _, hint := range task.Hints {
		text := strings.TrimSpace(hint)
		if text == "" || utf8.RuneCountInString(text) > 180 {
			return domain.CodeTask{}, fmt.Errorf("hint is empty or too long")
		}
		hints = append(hints, text)
	}

	return domain.CodeTask{
		Type:          codeTaskType,
		Title:         title,
		Description:   description,
		Language:      "javascript",
		EntryFunction: entry,
		FileName:      "solution.mjs",
		StarterCode:   starter,
		Examples: []domain.CodeExample{{
			Input:  exampleInput,
			Output: exampleOutput,
		}},
		Tests:      tests,
		TestSource: strings.TrimSpace(task.TestSource),
		Hints:      hints,
		Solution: domain.CodeSolution{
			Code:        approach,
			Explanation: explanation,
		},
	}, nil
}

func validStarter(starter, entry string) bool {
	if strings.Contains(starter, "return") {
		return false
	}
	if utf8.RuneCountInString(starter) > 300 {
		return false
	}

	return strings.Contains(starter, "export function "+entry)
}

func validTestSource(source, entry string) error {
	source = strings.TrimSpace(source)
	if source == "" || utf8.RuneCountInString(source) > 8000 {
		return fmt.Errorf("test source length is invalid")
	}
	if !strings.Contains(source, "node:test") || !strings.Contains(source, "node:assert/strict") {
		return fmt.Errorf("test source must use node:test")
	}
	if !strings.Contains(source, `"./solution.mjs"`) && !strings.Contains(source, `'./solution.mjs'`) {
		return fmt.Errorf("test source must import ./solution.mjs")
	}
	if !strings.Contains(source, entry) {
		return fmt.Errorf("test source does not use %s", entry)
	}

	lowered := strings.ToLower(source)
	for _, banned := range []string{
		"child_process",
		"node:fs",
		"node:http",
		"node:net",
		"process.env",
		"require(",
	} {
		if strings.Contains(lowered, banned) {
			return fmt.Errorf("test source uses a forbidden API")
		}
	}

	return nil
}

func alignTests(source string, listed []generatedCodeTest) ([]domain.CodeTest, error) {
	names, err := declaredTestNames(source)
	if err != nil {
		return nil, err
	}
	if len(names) < 3 || len(names) > 4 {
		return nil, fmt.Errorf("test source must declare 3 or 4 tests")
	}
	if len(names) != len(listed) {
		return nil, fmt.Errorf("test source declares %d tests, list has %d", len(names), len(listed))
	}

	if namesMatchList(names, listed) {
		tests := make([]domain.CodeTest, 0, len(listed))
		for _, test := range listed {
			id := strings.TrimSpace(test.ID)
			title := strings.TrimSpace(test.Title)
			if title == "" {
				title = id
			}
			tests = append(tests, domain.CodeTest{ID: id, Title: title})
		}
		return tests, nil
	}

	tests := make([]domain.CodeTest, 0, len(names))
	for index, name := range names {
		title := strings.TrimSpace(listed[index].Title)
		if title == "" {
			title = name
		}
		tests = append(tests, domain.CodeTest{ID: name, Title: title})
	}
	return tests, nil
}

func declaredTestNames(source string) ([]string, error) {
	locs := testCallPattern.FindAllStringSubmatchIndex(source, -1)
	names := make([]string, 0, len(locs))
	seen := make(map[string]struct{}, len(locs))
	for _, loc := range locs {
		quote := source[loc[2]:loc[3]]
		if loc[5] >= len(source) || source[loc[5]:loc[5]+1] != quote {
			continue
		}
		name := strings.TrimSpace(source[loc[4]:loc[5]])
		if name == "" {
			continue
		}
		if _, exists := seen[name]; exists {
			return nil, fmt.Errorf("test %s is duplicated", name)
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	return names, nil
}

func namesMatchList(names []string, listed []generatedCodeTest) bool {
	declared := make(map[string]struct{}, len(names))
	for _, name := range names {
		declared[name] = struct{}{}
	}
	seen := make(map[string]struct{}, len(listed))
	for _, test := range listed {
		id := strings.TrimSpace(test.ID)
		if _, ok := declared[id]; !ok {
			return false
		}
		if _, ok := seen[id]; ok {
			return false
		}
		seen[id] = struct{}{}
	}
	return len(seen) == len(declared)
}

func validApproach(approach string) bool {
	length := utf8.RuneCountInString(approach)
	if length == 0 || length > 160 {
		return false
	}
	if strings.Contains(approach, "function") || strings.Contains(approach, "return") {
		return false
	}

	return true
}

func jsonText(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if !json.Valid([]byte(text)) {
		return "", fmt.Errorf("is not JSON")
	}

	return text, nil
}
