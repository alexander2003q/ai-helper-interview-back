# Backend

HTTP API для создания опросника технического интервью.

## Запуск через Docker

Из корня проекта:

```bash
docker compose -f backend/docker-compose.yml up --build
```

API будет доступен на `http://localhost:8080`. Теоретические вопросы и задачи с кодом запрашиваются у Yandex AI Studio. Задачи с кодом создаются только для JavaScript.

Перед запуском добавьте в `backend/.env` ключ и каталог Yandex Cloud. Файл не коммитится:

```text
YANDEX_API_KEY=...
YANDEX_FOLDER_ID=...
```

Остальные настройки необязательны. По умолчанию используется модель `yandexgpt`, адрес Chat Completions `https://llm.api.cloud.yandex.net/v1` и бюджет одного вызова к модели 4 минуты. Этот адрес совпадает с Chat Completions в официальном SDK AI Studio. При необходимости его можно заменить, например на `https://ai.api.cloud.yandex.net/v1`.

## Интерактивная документация API

В Docker Compose добавлен Swagger UI. После запуска откройте:

```text
http://localhost:8081
```

В документации описаны формат запроса, успешный ответ и все ошибки. Нажмите **Try it out**, измените пример JSON и затем нажмите **Execute**. Создание сразу возвращает id. Готовый опросник смотрите отдельным GET, пока `status` не станет `ready`. Swagger проксирует `/api` во внутренний API-контейнер, поэтому браузеру не требуется обращаться к отдельному порту или проходить CORS-проверку.

OpenAPI-описание хранится в `api/openapi.yaml`. Если нужно изменить порт документации, одновременно добавьте новый origin в CORS:

```bash
SWAGGER_PORT=18081 \
CORS_ALLOWED_ORIGINS=http://localhost:5173,http://localhost:18081 \
docker compose -f backend/docker-compose.yml up --build
```

Если порт `8080` занят, его можно переопределить:

```bash
BACKEND_PORT=18080 docker compose -f backend/docker-compose.yml up --build
```

Остановка:

```bash
docker compose -f backend/docker-compose.yml down
```

## API

### `POST /api/v1/questionnaires`

Принимает настройки с первой страницы и сразу возвращает `202` с `id` и `status: pending`. Количество вопросов берётся из `trainingConfig.theory`, количество задач — из `trainingConfig.code`. После ответа backend один раз вызывает Yandex AI Studio и собирает вопросы a–d вместе с задачами. Готовый опросник забирается опросом `GET /api/v1/questionnaires/{id}`: `pending`, пока генерация идёт, `ready` вместе со всем опросником, `failed`, если модель не ответила. Если передан `focusTopics`, материалы составляются только по этим темам выбранных направлений. Задачи с кодом доступны только для направления JavaScript: у каждой есть скрытые тесты, которые не попадают в ответ. Готовая программа не генерируется. Вместо неё сохраняются короткий фрагмент приёма и текстовое объяснение. Число подсказок у задачи равно `hints.perTask`, а `attemptsPerTask` возвращается вместе с опросником. Хотя бы одна из секций должна быть включена и иметь count больше нуля.

Проверка решения: `POST /api/v1/questionnaires/{id}/tasks/{taskId}/attempts` с телом `{ "code": "..." }`. API собирает программу и запускает её в [Piston](https://github.com/engineer-man/piston). Сгенерированные задачи написаны на JavaScript: скрытый файл гоняется через `node:test`, а Piston только изолирует запуск. Промисы, замыкания, цикл событий, this и прототипы описываются обычными проверками в этом файле. Тот же отчёт сможет отдать адаптер другого языка, например Go. Фрагмент приёма и объяснение возвращаются, когда все тесты пройдены или попытки закончились.

Piston собирается из исходников (`piston.Dockerfile`): опубликованный образ `ghcr.io/engineer-man/piston` сейчас содержит пустые файлы API. Сервис требует privileged-режим и cgroup v2. После первого запуска установите рантайм Node, иначе проверка ответит `502`:

```bash
curl -X POST http://localhost:2000/api/v2/packages \
  -H 'Content-Type: application/json' \
  -d '{"language":"node","version":"20.11.1"}'
```

Пакет называется `node`, а в запросе выполнения язык — `javascript`. Python ставится так же пакетом `python`, если понадобится адаптер из `internal/provider/piston`.

```bash
curl -X POST http://localhost:8080/api/v1/questionnaires \
  -H 'Content-Type: application/json' \
  -d '{
    "topics": ["JavaScript"],
    "focusTopics": [{"direction": "JavaScript", "topics": ["Промисы", "Массивы"]}],
    "vacancy": "JavaScript, асинхронность",
    "level": "middle",
    "responseFormat": "text",
    "trainingConfig": {
      "theory": {"enabled": true, "count": 8},
      "code": {"enabled": true, "count": 2},
      "hints": {"enabled": true, "perTask": 2},
      "attemptsPerTask": 3
    }
  }'
```

Пока `correctAnswerId` и `explanation` возвращаются вместе с вопросом, поскольку фронтенд работает полностью локально. При подключении реального прохождения их следует перенести в отдельный endpoint проверки ответа.

## Архитектура

```text
backend/
├── cmd/api/                         # composition root и запуск сервера
├── internal/
│   ├── config/                      # конфигурация окружения
│   ├── domain/                      # бизнес-модели и валидация
│   ├── ports/                       # интерфейс генератора вопросов
│   ├── usecase/                     # сценарии приложения
│   ├── provider/memory/             # хранилище сессий и моковые вопросы для тестов
│   ├── provider/yandex/             # генерация вопросов a–d и задач с кодом через Yandex AI Studio
│   └── delivery/httpapi/            # HTTP handler, DTO и middleware
├── Dockerfile
└── docker-compose.yml
```

Зависимости направлены внутрь: HTTP-слой и генератор вопросов зависят от domain/usecase, а usecase работает только через интерфейс из `ports`.

## Проверки

Тесты автоматически выполняются при сборке Docker-образа:

```bash
docker compose -f backend/docker-compose.yml build
```
