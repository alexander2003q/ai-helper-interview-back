package yandex

import (
	"strings"
	"testing"
)

func TestParseCodeTasksKeepsApproachWithoutProgram(t *testing.T) {
	t.Parallel()

	tasks, err := parseCodeTasks(validCodeTasksJSON(2), 1, 2)
	if err != nil {
		t.Fatalf("parse code tasks: %v", err)
	}

	task := tasks[0]
	if task.Language != "javascript" || task.FileName != "solution.mjs" || task.EntryFunction != "sum" {
		t.Fatalf("unexpected task metadata: %+v", task)
	}
	if task.Solution.Code != "reduce с аккумулятором 0" || strings.Contains(task.Solution.Code, "return") {
		t.Fatalf("approach is a complete program: %+v", task.Solution)
	}
	if len(task.Tests) != 3 || !strings.Contains(task.TestSource, "node:test") || len(task.Hints) != 2 {
		t.Fatalf("unexpected tests or hints: %+v", task)
	}
	if strings.Contains(task.StarterCode, "return") || !strings.Contains(task.StarterCode, "export function sum") {
		t.Fatalf("starter is not an empty export: %s", task.StarterCode)
	}
}

func TestParseCodeTasksRejectsCompleteFunction(t *testing.T) {
	t.Parallel()

	raw := strings.Replace(validCodeTasksJSON(1), "reduce с аккумулятором 0", "return numbers.reduce((sum, value) => sum + value, 0)", 1)
	if _, err := parseCodeTasks(raw, 1, 1); err == nil {
		t.Fatal("expected a complete function to be rejected")
	}
}

func TestParseCodeTasksRejectsMissingNodeTest(t *testing.T) {
	t.Parallel()

	raw := strings.Replace(validCodeTasksJSON(0), "node:test", "node:fs", 1)
	if _, err := parseCodeTasks(raw, 1, 0); err == nil {
		t.Fatal("expected a test file without node:test to be rejected")
	}
}

func TestParseCodeTasksUsesNamesFromTheTestFile(t *testing.T) {
	t.Parallel()

	raw := strings.Replace(validCodeTasksJSON(0), `"id": "positive"`, `"id": "test1"`, 1)
	raw = strings.Replace(raw, `"id": "negative"`, `"id": "Test-2"`, 1)
	raw = strings.Replace(raw, `"title": "Пустой массив"`, `"title": ""`, 1)
	raw = strings.Replace(raw, "test('empty'", "test(\\n  'empty'", 1)

	tasks, err := parseCodeTasks(raw, 1, 0)
	if err != nil {
		t.Fatalf("parse mismatched test names: %v", err)
	}
	if tasks[0].Tests[0].ID != "positive" || tasks[0].Tests[1].ID != "negative" || tasks[0].Tests[2].ID != "empty" {
		t.Fatalf("expected names from the test file, got %+v", tasks[0].Tests)
	}
	if tasks[0].Tests[2].Title != "empty" {
		t.Fatalf("expected the file name as a title, got %+v", tasks[0].Tests[2])
	}
}

func TestParseCodeTasksRejectsTooFewTestCalls(t *testing.T) {
	t.Parallel()

	raw := strings.Replace(validCodeTasksJSON(0), "test('empty', () => { assert.equal(sum([]), 0) })\\n", "", 1)
	if _, err := parseCodeTasks(raw, 1, 0); err == nil {
		t.Fatal("expected a file with fewer tests than the list to be rejected")
	}
}

func validCodeTasksJSON(hints int) string {
	hintList := "[]"
	if hints == 1 {
		hintList = `["Идите по массиву слева направо."]`
	}
	if hints == 2 {
		hintList = `["Идите по массиву слева направо.","Начальное значение суммы — ноль."]`
	}

	task := `{
		"title": "Сумма чисел",
		"description": "Напишите функцию sum, которая принимает массив чисел и возвращает их сумму.",
		"entryFunction": "sum",
		"starterCode": "export function sum(numbers) {\n  // Напишите решение\n\n}",
		"examples": [{"input": "[1, 2, 3]", "output": "6"}],
		"tests": [
			{"id": "positive", "title": "Положительные числа"},
			{"id": "negative", "title": "Отрицательные числа"},
			{"id": "empty", "title": "Пустой массив"}
		],
		"testSource": "import test from 'node:test'\nimport assert from 'node:assert/strict'\nimport { sum } from './solution.mjs'\n\ntest('positive', () => { assert.equal(sum([1, 2, 3]), 6) })\ntest('negative', () => { assert.equal(sum([-1, 2]), 1) })\ntest('empty', () => { assert.equal(sum([]), 0) })\n",
		"hints": ` + hintList + `,
		"approach": "reduce с аккумулятором 0",
		"explanation": "Обход складывает числа в аккумулятор. Ноль на старте даёт 0 для пустого массива."
	}`

	return `{"tasks":[` + task + `]}`
}
