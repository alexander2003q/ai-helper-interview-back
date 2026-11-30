package yandex

import (
	"fmt"
	"strings"

	"ai-helper-interview/backend/internal/domain"
)

const theorySystemPrompt = `Ты составляешь теоретические вопросы технического интервью на русском языке.
У каждого вопроса ровно четыре варианта с id a, b, c и d и один правильный ответ.
explanation объясняет, почему верный ответ верен.
У каждого неверного варианта explanation объясняет, почему он неверен.
У верного варианта explanation оставь пустым.
Вопросы разные и соответствуют направлениям, темам направлений, описанию вакансии и уровню.
Если у направления перечислены темы, вопросы по нему проверяют только эти темы.
Направление без списка тем покрывай целиком.
Не пиши задачи с кодом и не добавляй текст вне JSON.`

func theoryMessages(input domain.TheoryGenerationInput) []chatMessage {
	return []chatMessage{
		{Role: "system", Content: theorySystemPrompt},
		{Role: "user", Content: userPrompt(input)},
	}
}

func userPrompt(input domain.TheoryGenerationInput) string {
	vacancy := strings.TrimSpace(input.Vacancy)
	if vacancy == "" {
		vacancy = "не указано"
	}

	return fmt.Sprintf(
		"Составь %d теоретических вопросов.\nНаправления: %s.\n%s\nУровень: %s.\nОписание вакансии: %s.\nЯзык вопросов и ответов: русский.",
		input.Count,
		strings.Join(input.Topics, ", "),
		focusTopicsPrompt(input.Topics, input.FocusTopics),
		input.Level.DisplayName(),
		vacancy,
	)
}

func focusTopicsPrompt(directions []string, groups []domain.FocusTopicGroup) string {
	if len(groups) == 0 {
		return "Темы направлений не выбраны: покрой каждое направление целиком."
	}

	covered := make(map[string]struct{}, len(groups))
	var builder strings.Builder
	builder.WriteString("Темы направлений, по которым нужно составить вопросы:\n")
	for _, group := range groups {
		covered[group.Direction] = struct{}{}
		builder.WriteString("- ")
		builder.WriteString(group.Direction)
		builder.WriteString(": ")
		builder.WriteString(strings.Join(group.Topics, ", "))
		builder.WriteString(".\n")
	}

	var open []string
	for _, direction := range directions {
		if _, ok := covered[direction]; !ok {
			open = append(open, direction)
		}
	}
	if len(open) > 0 {
		builder.WriteString("Для направлений ")
		builder.WriteString(strings.Join(open, ", "))
		builder.WriteString(" темы не выбраны: покрой их целиком.\n")
	}
	builder.WriteString("Вопрос по направлению с перечисленными темами относится к одной из этих тем. Не выходи за список тем этого направления.")

	return builder.String()
}

const codeSystemPrompt = `Ты составляешь микро-задачи с кодом для технического интервью на русском языке.
У задачи одна экспортируемая функция на JavaScript. Кандидат пишет solution.mjs.
Скрытая проверка — файл task.test.mjs. Его полный исходник положи в testSource.
Файл импортирует test из node:test, assert из node:assert/strict и функцию из "./solution.mjs".
В tests ровно 3 или 4 пункта. id — короткое латинское имя, и первый аргумент test('id') или it('id') в testSource равен этому id. Пробел после скобки допустим.
Проверки пиши через assert.equal, assert.deepEqual или assert.ok.
Если тема — промисы или асинхронность, передай функции настоящие промисы с задержкой и дождись результата. Синхронный массив на входе не используй.
Если тема — замыкания, вызови возвращённую функцию несколько раз и проверь накопленное состояние.
Если тема — this, вызови функцию через call с отдельным получателем.
Если тема — прототипы или классы, проверь, что метод лежит на прототипе, а не собственным свойством.
Если тема — event loop, проверь порядок sync, microtask и timer через queueMicrotask и setTimeout.
Для массивов и объектов сравни результат обычным assert.
Другие import запрещены. Нельзя использовать fs, child_process, http, net, process.env, DOM, сеть и React.
Не составляй задачи про области видимости, модули и сборщик мусора.
starterCode содержит только export function и комментарий, без return и без решения.
examples — один публичный пример. input и output — текст JSON, их не исполняй.
approach — короткий фрагмент приёма на 1–2 строки, без слова function и без return.
explanation объясняет механизм обычным текстом.
hints не раскрывают готовое решение.
Не добавляй текст вне JSON.`

func codeMessages(input domain.CodeGenerationInput) []chatMessage {
	return []chatMessage{
		{Role: "system", Content: codeSystemPrompt},
		{Role: "user", Content: codeUserPrompt(input)},
	}
}

func codeUserPrompt(input domain.CodeGenerationInput) string {
	vacancy := strings.TrimSpace(input.Vacancy)
	if vacancy == "" {
		vacancy = "не указано"
	}

	hints := "Поле hints оставь пустым массивом."
	if input.HintsPerTask > 0 {
		hints = fmt.Sprintf("У каждой задачи ровно %d подсказки.", input.HintsPerTask)
	}

	return fmt.Sprintf(
		"Составь %d разные микро-задачи с кодом.\nНаправления: %s.\n%s\nУровень: %s.\nОписание вакансии: %s.\n%s\nЯзык условия, подсказок и объяснения: русский.",
		input.Count,
		strings.Join(input.Topics, ", "),
		codeFocusPrompt(input.Topics, input.FocusTopics),
		input.Level.DisplayName(),
		vacancy,
		hints,
	)
}

func trainingMessages(
	input domain.CreateQuestionnaireInput,
	codeInput domain.CodeGenerationInput,
) []chatMessage {
	theory := domain.TrainingRequested(input.Config.Theory)
	code := domain.TrainingRequested(input.Config.Code)
	theoryInput := domain.TheoryGenerationInput{
		Topics:      input.Topics,
		FocusTopics: input.FocusTopics,
		Vacancy:     input.Vacancy,
		Level:       input.Level,
		Count:       input.Config.Theory.Count,
	}

	switch {
	case theory && !code:
		return theoryMessages(theoryInput)
	case code && !theory:
		return codeMessages(codeInput)
	default:
		return []chatMessage{
			{
				Role: "system",
				Content: theorySystemPrompt + "\n" + codeSystemPrompt +
					"\nВерни один JSON с полями questions и tasks. Вопросы остаются вопросами a–d, задачи с кодом лежат только в tasks.",
			},
			{
				Role:    "user",
				Content: userPrompt(theoryInput) + "\n" + codeUserPrompt(codeInput),
			},
		}
	}
}

func codeFocusPrompt(directions []string, groups []domain.FocusTopicGroup) string {
	if len(groups) == 0 {
		return "Темы направлений не выбраны: покрой направление задачами с честными проверками."
	}

	covered := make(map[string]struct{}, len(groups))
	var builder strings.Builder
	builder.WriteString("Темы, по которым нужно составить задачи:\n")
	for _, group := range groups {
		covered[group.Direction] = struct{}{}
		builder.WriteString("- ")
		builder.WriteString(group.Direction)
		builder.WriteString(": ")
		builder.WriteString(strings.Join(group.Topics, ", "))
		builder.WriteString(".\n")
	}

	var open []string
	for _, direction := range directions {
		if _, ok := covered[direction]; !ok {
			open = append(open, direction)
		}
	}
	if len(open) > 0 {
		builder.WriteString("Для направлений ")
		builder.WriteString(strings.Join(open, ", "))
		builder.WriteString(" темы не выбраны: покрой их задачами с честными проверками.\n")
	}
	builder.WriteString("Задача по направлению с перечисленными темами относится к одной из этих тем.")

	return builder.String()
}
