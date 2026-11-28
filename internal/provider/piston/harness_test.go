package piston

import (
	"strings"
	"testing"
)

func TestJavaScriptHarnessKeepsUserCodeSeparate(t *testing.T) {
	t.Parallel()

	userCode := "function uniqueValues(items) {\n  return [...new Set(items)]\n}"
	program, err := javascriptHarness{}.Build("uniqueValues", userCode, "[1,1]")
	if err != nil {
		t.Fatalf("build program: %v", err)
	}
	if program.Language != "javascript" || program.Stdin != "[1,1]" || len(program.Files) != 2 {
		t.Fatalf("unexpected program: %+v", program)
	}
	if program.Files[0].Name != "runner.js" || program.Files[1].Name != "solution.js" {
		t.Fatalf("unexpected files: %+v", program.Files)
	}
	if program.Files[1].Content != userCode {
		t.Fatalf("user code was rewritten: %s", program.Files[1].Content)
	}
	if !strings.Contains(program.Files[0].Content, "uniqueValues") || !strings.Contains(program.Files[0].Content, "Promise.resolve") {
		t.Fatalf("runner does not call the entry function: %s", program.Files[0].Content)
	}
}

func TestJavaScriptHarnessRejectsUnsafeEntry(t *testing.T) {
	t.Parallel()

	if _, err := (javascriptHarness{}).Build("uniqueValues; process.exit(0)", "function uniqueValues(){}", "[]"); err == nil {
		t.Fatal("expected unsafe entry function to be rejected")
	}
}

func TestPythonHarnessUsesAsyncRunner(t *testing.T) {
	t.Parallel()

	program, err := pythonHarness{}.Build("unique_values", "def unique_values(items):\n    return items\n", "[]")
	if err != nil {
		t.Fatalf("build program: %v", err)
	}
	if program.Language != "python" || !strings.Contains(program.Files[0].Content, "asyncio.run") {
		t.Fatalf("python runner does not await coroutines: %+v", program)
	}
	if !strings.Contains(program.Files[0].Content, "unique_values") {
		t.Fatalf("python runner lost the entry function: %s", program.Files[0].Content)
	}
}
