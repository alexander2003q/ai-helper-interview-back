package piston

import (
	"fmt"
	"regexp"
	"strings"
)

type File struct {
	Name    string
	Content string
}

type Program struct {
	Language string
	Files    []File
	Stdin    string
}

type Harness interface {
	Language() string
	Build(entry string, userCode string, inputJSON string) (Program, error)
}

func Harnesses() map[string]Harness {
	return map[string]Harness{
		"javascript": javascriptHarness{},
		"python":     pythonHarness{},
	}
}

var (
	javascriptEntry = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)
	pythonEntry     = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

type javascriptHarness struct{}

func (javascriptHarness) Language() string { return "javascript" }

func (javascriptHarness) Build(entry, userCode, inputJSON string) (Program, error) {
	if !javascriptEntry.MatchString(entry) {
		return Program{}, fmt.Errorf("некорректное имя функции %q", entry)
	}

	runner := strings.ReplaceAll(javascriptRunner, "{{entry}}", entry)
	return Program{
		Language: "javascript",
		Stdin:    inputJSON,
		Files: []File{
			{Name: "runner.js", Content: runner},
			{Name: "solution.js", Content: userCode},
		},
	}, nil
}

type pythonHarness struct{}

func (pythonHarness) Language() string { return "python" }

func (pythonHarness) Build(entry, userCode, inputJSON string) (Program, error) {
	if !pythonEntry.MatchString(entry) {
		return Program{}, fmt.Errorf("некорректное имя функции %q", entry)
	}

	runner := strings.ReplaceAll(pythonRunner, "{{entry}}", entry)
	return Program{
		Language: "python",
		Stdin:    inputJSON,
		Files: []File{
			{Name: "runner.py", Content: runner},
			{Name: "solution.py", Content: userCode},
		},
	}, nil
}

const javascriptRunner = `const fs = require("fs")
const vm = require("vm")

const input = JSON.parse(fs.readFileSync(0, "utf8"))
const userCode = fs.readFileSync(__dirname + "/solution.js", "utf8")
const context = vm.createContext({
  console,
  Promise,
  setTimeout,
  clearTimeout,
  setInterval,
  clearInterval,
  queueMicrotask,
  TextEncoder,
  TextDecoder,
  URL,
  URLSearchParams,
  Buffer,
})

let fn
try {
  fn = vm.runInContext(userCode + "\n{{entry}}", context, {
    filename: "solution.js",
    timeout: 2000,
  })
} catch (error) {
  console.error(error && error.message ? error.message : String(error))
  process.exit(1)
}

if (typeof fn !== "function") {
  console.error("Не найдена функция {{entry}}")
  process.exit(1)
}

Promise.resolve(fn(input))
  .then((value) => {
    if (typeof value === "undefined") {
      console.error("Функция ничего не вернула")
      process.exit(1)
    }
    process.stdout.write(JSON.stringify(value))
  })
  .catch((error) => {
    console.error(error && error.message ? error.message : String(error))
    process.exit(1)
  })
`

const pythonRunner = `import asyncio
import inspect
import json
import pathlib
import sys

source = pathlib.Path("solution.py").read_text(encoding="utf-8")
namespace = {"__name__": "solution"}
exec(compile(source, "solution.py", "exec"), namespace)

fn = namespace.get("{{entry}}")
if not callable(fn):
    sys.stderr.write("Не найдена функция {{entry}}\n")
    sys.exit(1)

value = fn(json.loads(sys.stdin.read()))
if inspect.iscoroutine(value):
    value = asyncio.run(value)
if value is None:
    sys.stderr.write("Функция ничего не вернула\n")
    sys.exit(1)

sys.stdout.write(json.dumps(value, ensure_ascii=False))
`
