package yandex

import (
	"fmt"
	"strings"

	"ai-helper-interview/backend/internal/domain"
	jslang "ai-helper-interview/backend/internal/provider/yandex/codelang/javascript"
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

const codeTaskRules = `Ты составляешь микро-задачи с кодом для технического интервью на русском языке.
У задачи одна экспортируемая функция. Кандидат пишет её в solution.mjs.
Скрытые проверки — целый файл task.test.mjs в поле testSource. Отдельного списка тестов нет.

Каждая задача проверяет один навык. Навык — тема из запроса, прочитанная вместе с уровнем и описанием вакансии.
Описание вакансии задаёт сценарий и данные. Оно не заменяет навык и не превращает задачу в пересказ вакансии.
Уровень junior проверяет один механизм и понятные края. Middle добавляет менее очевидный край. Senior оставляет один механизм и добавляет ещё одно ограничение. Функция по-прежнему одна.
Если тем несколько, каждая задача берёт одну из них и не смешивает остальные.

Сначала назови механизм: что обязано произойти во время выполнения, а не только какое значение получится в конце.
Условие, публичный пример и тесты описывают один и тот же контракт.
Сначала запиши в description полный контракт: аргументы, успешный результат и каждый край, который потом попадёт в тесты.
Для каждого края в description сказано, что функция делает: что возвращает, что отклоняет или какую ошибку сообщает.
Тест не проверяет вход, о котором в description ничего не сказано.
Публичный пример показывает один обычный случай. Краевые случаи остаются в тексте условия.
Верное решение проходит каждый тест. Результат примера совпадает с тем, что проверяет соответствующий тест.

Тесты проверяют механизм, а не только конечный результат.
Минимум два теста не проходит решение, которое возвращает верный результат, не используя этот механизм.
Остальные тесты проверяют обычный случай, края и публичный пример.
Входные данные — настоящие значения этого механизма. Заготовка, в которой механизм уже выполнен, не подходит.
Если навык в том, как получается значение, не ограничивайся сравнением уже готового результата.

Для известных тем приём проверки приходит в сообщении пользователя.
Если темы там нет, назови механизм сам и так же отсей подделку.
Не копируй пример файла на другую тему. Пример показывает только форму.`

var javascriptLanguage = jslang.Language()

var codeSystemPrompt = codeTaskRules + "\n\n" + javascriptLanguage.Format + "\n\n" + javascriptLanguage.Quirks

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
		"Число задач: %d. Каждая проверяет один навык.\nНаправления: %s.\n%s\nУровень: %s.\nОписание вакансии: %s.\n%s\n%s\nЯзык условия, подсказок и объяснения: русский.",
		input.Count,
		strings.Join(input.Topics, ", "),
		codeFocusPrompt(input.Topics, input.FocusTopics),
		input.Level.DisplayName(),
		vacancy,
		javascriptLanguage.SkillChecks(selectedCodeTopics(input.FocusTopics)),
		hints,
	)
}

func selectedCodeTopics(groups []domain.FocusTopicGroup) []string {
	selected := make([]string, 0)
	seen := make(map[string]struct{})
	for _, group := range groups {
		for _, topic := range group.Topics {
			topic = strings.TrimSpace(topic)
			if topic == "" {
				continue
			}
			if _, ok := seen[topic]; ok {
				continue
			}
			seen[topic] = struct{}{}
			selected = append(selected, topic)
		}
	}

	return selected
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
