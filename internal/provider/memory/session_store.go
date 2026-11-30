package memory

import (
	"context"
	"sync"
	"time"

	"ai-helper-interview/backend/internal/domain"
)

type SessionStore struct {
	mu       sync.Mutex
	now      func() time.Time
	sessions map[string]domain.TrainingSession
}

func NewSessionStore() *SessionStore {
	return &SessionStore{
		now:      time.Now,
		sessions: make(map[string]domain.TrainingSession),
	}
}

func (s *SessionStore) Save(ctx context.Context, session domain.TrainingSession) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.ID] = cloneSession(session)
	return nil
}

func (s *SessionStore) Load(ctx context.Context, id string) (domain.TrainingSession, error) {
	if err := ctx.Err(); err != nil {
		return domain.TrainingSession{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[id]
	if !ok || !s.now().Before(session.ExpiresAt) {
		delete(s.sessions, id)
		return domain.TrainingSession{}, domain.ErrSessionNotFound
	}

	return cloneSession(session), nil
}

func (s *SessionStore) FinishGeneration(
	ctx context.Context,
	id string,
	questionnaire domain.Questionnaire,
	failed bool,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	session, ok := s.sessions[id]
	if !ok || !s.now().Before(session.ExpiresAt) {
		delete(s.sessions, id)
		return domain.ErrSessionNotFound
	}

	if failed {
		session.Status = domain.GenerationFailed
		s.sessions[id] = session
		return nil
	}

	tasks := make(map[int]domain.SessionCodeTask, len(questionnaire.CodeTasks))
	for _, task := range questionnaire.CodeTasks {
		tasks[task.ID] = domain.SessionCodeTask{Task: task}
	}
	session.Status = domain.GenerationReady
	session.Questionnaire = questionnaire
	session.CodeTasks = tasks
	s.sessions[id] = cloneSession(session)
	return nil
}

func cloneSession(session domain.TrainingSession) domain.TrainingSession {
	tasks := make(map[int]domain.SessionCodeTask, len(session.CodeTasks))
	for id, task := range session.CodeTasks {
		task.Task = cloneCodeTask(task.Task)
		tasks[id] = task
	}
	session.CodeTasks = tasks
	session.Questionnaire = cloneQuestionnaire(session.Questionnaire)
	return session
}

func cloneQuestionnaire(questionnaire domain.Questionnaire) domain.Questionnaire {
	questionnaire.Topics = append([]string(nil), questionnaire.Topics...)

	questions := make([]domain.Question, len(questionnaire.Questions))
	for index, question := range questionnaire.Questions {
		question.Answers = append([]domain.Answer(nil), question.Answers...)
		questions[index] = question
	}
	questionnaire.Questions = questions

	tasks := make([]domain.CodeTask, len(questionnaire.CodeTasks))
	for index, task := range questionnaire.CodeTasks {
		tasks[index] = cloneCodeTask(task)
	}
	questionnaire.CodeTasks = tasks
	return questionnaire
}

func cloneCodeTask(task domain.CodeTask) domain.CodeTask {
	task.Examples = append([]domain.CodeExample(nil), task.Examples...)
	task.Tests = append([]domain.CodeTest(nil), task.Tests...)
	task.Hints = append([]string(nil), task.Hints...)
	return task
}
