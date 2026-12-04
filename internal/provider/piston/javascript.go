package piston

import (
	"fmt"
	"regexp"

	"ai-helper-interview/backend/internal/domain"
)

var javascriptEntry = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

type javascriptRunner struct{}

func (javascriptRunner) Language() string { return "javascript" }

func (javascriptRunner) Build(task domain.CodeTask, userCode string) (Program, error) {
	if !javascriptEntry.MatchString(task.EntryFunction) {
		return Program{}, fmt.Errorf("некорректное имя функции %q", task.EntryFunction)
	}
	if task.TestSource == "" {
		return Program{}, fmt.Errorf("нет файла тестов")
	}

	return Program{
		Language: "javascript",
		Files: []File{
			{Name: "run.mjs", Content: javascriptTestRunner},
			{Name: "solution.mjs", Content: userCode},
			{Name: "task.test.mjs", Content: task.TestSource},
		},
	}, nil
}

const javascriptTestRunner = `import fs from 'node:fs'
import { run } from 'node:test'
import { fileURLToPath } from 'node:url'

const tests = []
const stderr = []
let crash = ''

function text(error) {
  if (!error) {
    return ''
  }
  return String(error.message || error).split('\n')[0].trim().slice(0, 180)
}

function safe(message) {
  if (!message || /expected/i.test(message)) {
    return 'Проверка не пройдена'
  }
  return message
}

function fileError() {
  for (const line of stderr) {
    const message = String(line).trim()
    if (/SyntaxError|ReferenceError|TypeError|Error:/.test(message)) {
      return safe(message.slice(0, 180))
    }
  }
  return ''
}

function record(event, passed) {
  const details = event.details || {}
  const name = event.name || ''
  if (details.type === 'suite' || name === '' || name.endsWith('task.test.mjs')) {
    if (!passed) {
      crash = fileError() || 'Проверка не запустилась'
    }
    return
  }
  tests.push({
    name,
    passed,
    message: passed ? '' : safe(text(details.error)),
  })
}

const stream = run({
  files: [fileURLToPath(new URL('./task.test.mjs', import.meta.url))],
})
stream.on('test:pass', (event) => record(event, true))
stream.on('test:fail', (event) => record(event, false))
stream.on('test:stderr', (event) => {
  const message = String(event.message || '').trim()
  if (message) {
    stderr.push(message)
  }
})

process.on('beforeExit', () => {
  fs.writeSync(1, JSON.stringify({ tests, message: crash }))
  process.exitCode = 0
})
`
