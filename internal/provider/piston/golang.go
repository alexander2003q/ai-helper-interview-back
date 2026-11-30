package piston

import (
	"fmt"
	"regexp"

	"ai-helper-interview/backend/internal/domain"
)

// goRunner is the same adapter shape as JavaScript, for a later Go direction.
// Generated tasks do not use it yet. Piston starts run.go, which runs
// go test -json and prints the shared suite report. A subtest name after "/"
// is the public test id, so TestSum/empty becomes "empty".
var goEntry = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type goRunner struct{}

func (goRunner) Language() string { return "go" }

func (goRunner) Build(task domain.CodeTask, userCode string) (Program, error) {
	if !goEntry.MatchString(task.EntryFunction) {
		return Program{}, fmt.Errorf("некорректное имя функции %q", task.EntryFunction)
	}
	if task.TestSource == "" {
		return Program{}, fmt.Errorf("нет файла тестов")
	}

	return Program{
		Language: "go",
		Files: []File{
			{Name: "run.go", Content: goTestRunner},
			{Name: "solution/go.mod", Content: "module solution\n\ngo 1.23\n"},
			{Name: "solution/solution.go", Content: userCode},
			{Name: "solution/solution_test.go", Content: task.TestSource},
		},
	}, nil
}

const goTestRunner = `package main

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
)

type goEvent struct {
	Action string
	Test   string
}

func main() {
	command := exec.Command("go", "test", "-json", "./solution")
	output, err := command.Output()

	type row struct {
		passed bool
		failed bool
	}
	rows := map[string]*row{}
	order := make([]string, 0)
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		var event goEvent
		if json.Unmarshal(scanner.Bytes(), &event) != nil || event.Test == "" {
			continue
		}
		name := event.Test
		if slash := strings.LastIndex(name, "/"); slash >= 0 {
			name = name[slash+1:]
		}
		current := rows[name]
		if current == nil {
			current = &row{}
			rows[name] = current
			order = append(order, name)
		}
		switch event.Action {
		case "pass":
			current.passed = true
		case "fail":
			current.failed = true
			current.passed = false
		}
	}

	tests := make([]map[string]any, 0, len(order))
	for _, name := range order {
		current := rows[name]
		if !current.passed && !current.failed {
			continue
		}
		message := ""
		if !current.passed {
			message = "Проверка не пройдена"
		}
		tests = append(tests, map[string]any{
			"name":    name,
			"passed":  current.passed,
			"message": message,
		})
	}

	crash := ""
	if err != nil && len(tests) == 0 {
		crash = "Проверка не запустилась"
	}
	encoded, _ := json.Marshal(map[string]any{"tests": tests, "message": crash})
	os.Stdout.Write(encoded)
}
`
