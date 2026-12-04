package piston

import "ai-helper-interview/backend/internal/domain"

type File struct {
	Name    string
	Content string
}

type Program struct {
	Language string
	Files    []File
	Stdin    string
}

// Runner turns a candidate solution into files for one language.
// The first file is the program Piston starts. It must print a suite report:
// {"tests":[{"name":"...","passed":true,"message":""}]}
type Runner interface {
	Language() string
	Build(task domain.CodeTask, userCode string) (Program, error)
}

func Runners() map[string]Runner {
	return map[string]Runner{
		"javascript": javascriptRunner{},
		"go":         goRunner{},
	}
}
