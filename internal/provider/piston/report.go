package piston

import (
	"encoding/json"
	"regexp"
	"strings"
	"unicode/utf8"

	"ai-helper-interview/backend/internal/domain"
)

var expectedLeak = regexp.MustCompile(`(?i)expected`)

type suiteReport struct {
	Tests   []suiteTest `json:"tests"`
	Message string      `json:"message"`
}

type suiteTest struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

func parseSuiteReport(task domain.CodeTask, stdout string) ([]domain.CodeTestResult, error) {
	report, ok := lastSuiteReport(stdout)
	if !ok || len(report.Tests) == 0 {
		message := "Проверка не запустилась"
		if ok {
			if text := strings.TrimSpace(report.Message); text != "" {
				message = text
			}
		}
		return failAll(task, message), nil
	}

	byName := make(map[string]suiteTest, len(report.Tests))
	for _, test := range report.Tests {
		byName[test.Name] = test
	}

	results := make([]domain.CodeTestResult, 0, len(task.Tests))
	for _, test := range task.Tests {
		row, ok := byName[test.ID]
		if !ok {
			results = append(results, domain.CodeTestResult{
				ID:      test.ID,
				Title:   test.Title,
				Message: "Тест не запустился",
			})
			continue
		}
		result := domain.CodeTestResult{ID: test.ID, Title: test.Title, Passed: row.Passed}
		if !row.Passed {
			result.Message = safeMessage(row.Message)
		}
		results = append(results, result)
	}

	return results, nil
}

func lastSuiteReport(stdout string) (suiteReport, bool) {
	decoder := json.NewDecoder(strings.NewReader(strings.TrimSpace(stdout)))
	var report suiteReport
	found := false
	for {
		var next suiteReport
		if err := decoder.Decode(&next); err != nil {
			break
		}
		report = next
		found = true
	}

	return report, found
}

func failAll(task domain.CodeTask, message string) []domain.CodeTestResult {
	text := strings.TrimSpace(message)
	if text == "" {
		text = "Проверка не запустилась"
	} else {
		text = safeMessage(text)
	}

	results := make([]domain.CodeTestResult, 0, len(task.Tests))
	for _, test := range task.Tests {
		results = append(results, domain.CodeTestResult{
			ID:      test.ID,
			Title:   test.Title,
			Message: text,
		})
	}

	return results
}

func safeMessage(message string) string {
	message = strings.TrimSpace(message)
	if index := strings.IndexByte(message, '\n'); index >= 0 {
		message = strings.TrimSpace(message[:index])
	}
	if message == "" || expectedLeak.MatchString(message) {
		return "Проверка не пройдена"
	}

	return truncateRunes(message, 180)
}

func truncateRunes(message string, limit int) string {
	if utf8.RuneCountInString(message) <= limit {
		return message
	}

	runes := []rune(message)
	return string(runes[:limit])
}
