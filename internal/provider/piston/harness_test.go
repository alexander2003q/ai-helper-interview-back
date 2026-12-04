package piston

import (
	"strings"
	"testing"

	"ai-helper-interview/backend/internal/domain"
)

func TestJavaScriptRunnerKeepsUserCodeSeparate(t *testing.T) {
	t.Parallel()

	userCode := "export function uniqueValues(items) {\n  return [...new Set(items)]\n}"
	task := domain.CodeTask{
		EntryFunction: "uniqueValues",
		TestSource:    "import test from 'node:test'\n",
	}
	program, err := javascriptRunner{}.Build(task, userCode)
	if err != nil {
		t.Fatalf("build program: %v", err)
	}
	if program.Language != "javascript" || len(program.Files) != 3 {
		t.Fatalf("unexpected program: %+v", program)
	}
	if program.Files[0].Name != "run.mjs" || program.Files[1].Name != "solution.mjs" || program.Files[2].Name != "task.test.mjs" {
		t.Fatalf("unexpected files: %+v", program.Files)
	}
	if program.Files[1].Content != userCode || program.Files[2].Content != task.TestSource {
		t.Fatal("user code or tests were rewritten")
	}
	if strings.Contains(program.Files[0].Content, "uniqueValues") || !strings.Contains(program.Files[0].Content, "node:test") {
		t.Fatal("runner must stay generic and start node:test")
	}
	if !strings.Contains(program.Files[0].Content, "beforeExit") || !strings.Contains(program.Files[0].Content, "exitCode = 0") {
		t.Fatal("runner must print the report and exit successfully after node:test")
	}
}

func TestJavaScriptRunnerRejectsUnsafeEntry(t *testing.T) {
	t.Parallel()

	task := domain.CodeTask{EntryFunction: "uniqueValues; process.exit(0)", TestSource: "test"}
	if _, err := (javascriptRunner{}).Build(task, "export function uniqueValues() {}"); err == nil {
		t.Fatal("expected unsafe entry function to be rejected")
	}
}

func TestGoRunnerUsesSharedReport(t *testing.T) {
	t.Parallel()

	userCode := "package solution\n\nfunc Sum(numbers []int) int { return 0 }\n"
	testSource := "package solution\n"
	program, err := goRunner{}.Build(domain.CodeTask{
		EntryFunction: "Sum",
		TestSource:    testSource,
	}, userCode)
	if err != nil {
		t.Fatalf("build program: %v", err)
	}
	if program.Language != "go" || program.Files[0].Name != "run.go" {
		t.Fatalf("go adapter must start from run.go: %+v", program.Files)
	}
	if !strings.Contains(program.Files[0].Content, `"go", "test"`) || !strings.Contains(program.Files[0].Content, `"tests"`) {
		t.Fatal("go runner does not convert go test into the shared report")
	}
	if program.Files[2].Content != userCode || program.Files[3].Content != testSource {
		t.Fatal("go solution or tests were rewritten")
	}
}

func TestParseSuiteReportHidesExpectedValues(t *testing.T) {
	t.Parallel()

	task := domain.CodeTask{Tests: []domain.CodeTest{{ID: "positive", Title: "Числа"}}}
	results, err := parseSuiteReport(task, `{"tests":[{"name":"positive","passed":false,"message":"Expected values to be strictly equal"}]}`)
	if err != nil {
		t.Fatalf("parse report: %v", err)
	}
	if len(results) != 1 || results[0].Passed || results[0].Message != "Проверка не пройдена" {
		t.Fatalf("expected value leaked: %+v", results)
	}
}

func TestParseSuiteReportMarksMissingTest(t *testing.T) {
	t.Parallel()

	task := domain.CodeTask{Tests: []domain.CodeTest{{ID: "empty", Title: "Пустой массив"}}}
	results, err := parseSuiteReport(task, `{"tests":[{"name":"other","passed":true}]}`)
	if err != nil {
		t.Fatalf("parse report: %v", err)
	}
	if results[0].Passed || results[0].Message != "Тест не запустился" {
		t.Fatalf("missing test was accepted: %+v", results)
	}
}
