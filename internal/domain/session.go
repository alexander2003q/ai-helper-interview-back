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

type GenerationStatus string

const (
	GenerationPending GenerationStatus = "pending"
	GenerationReady   GenerationStatus = "ready"
	GenerationFailed  GenerationStatus = "failed"
)

// Generation is the short POST receipt and the later GET result.
// Questionnaire is set only when Status is ready.
type Generation struct {
	ID            string
	Status        GenerationStatus
	Questionnaire *Questionnaire
}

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
	Status          GenerationStatus
	Questionnaire   Questionnaire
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
