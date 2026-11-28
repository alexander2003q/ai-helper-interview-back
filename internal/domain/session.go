package domain

import (
	"errors"
	"time"
)

var (
	ErrSessionNotFound   = errors.New("training session not found")
	ErrTaskNotFound      = errors.New("code task not found")
	ErrAttemptsExhausted = errors.New("attempts exhausted")
)

// ProgramFailure means the candidate program ran and failed.
// The message is safe to show: it does not include the expected output.
type ProgramFailure struct {
	Message string
}

func (e *ProgramFailure) Error() string {
	return e.Message
}

type SessionCodeTask struct {
	Task         CodeTask
	AttemptsUsed int
	Solved       bool
}

type TrainingSession struct {
	ID              string
	ExpiresAt       time.Time
	AttemptsPerTask int
	CodeTasks       map[int]SessionCodeTask
}

type CodeTestResult struct {
	ID      string
	Title   string
	Passed  bool
	Message string
}

type CodeAttempt struct {
	Passed       bool
	Attempt      int
	AttemptsLeft int
	Results      []CodeTestResult
	Solution     *CodeSolution
}
