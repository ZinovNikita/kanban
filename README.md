# Кабан — Kanban-доска для командной работы

Kanban-система управления задачами: доски, колонки, карточки, участники, комментарии, дедлайны, drag&drop и realtime-обновления.

## Возможности

### MVP

- **Пользователи и доступ** — регистрация и логин (по имени или email), сессии в HttpOnly-куке; у доски есть владелец и участники.
- **Доски** — создание, редактирование, удаление (задачи переносятся в «Мусорку»); список досок пользователя.
- **Колонки** — создание, переименование, удаление.
- **Карточки** — создание и редактирование `title` и `description` (markdown-редактор); перемещение между колонками drag&drop (`vue-draggable-plus`); порядок внутри колонки; назначение исполнителя; дедлайн.
- **Комментарии** — комментарии к карточке, realtime-доставка участникам.

### Расширения

- **Теги** — свободные метки на карточке (`jsonb`), фильтрация по ним.
- **Чек-лист** — пункты «текст + отметка» внутри карточки; состав меняет создатель, галочки ставят участники.
- **Вложения** — файлы до 10 МБ на карточку, хранение в MinIO (S3-совместимое хранилище).
- **История изменений (audit log)** — журнал `create/update/delete` по сущностям с вкладкой «История» в карточке.
- **Realtime через WebSocket** — перемещения карточек (`task_moved`) и комментарии (`comment_created`) приходят всем участникам без перезагрузки; автопереподключение с экспоненциальной задержкой.
- **Поиск** — поиск карточек (`/api/tasks/search`) и пользователей для назначения исполнителя.
- **Шаблоны досок** — сохранённые наборы колонок, разворачиваются в новую доску одной кнопкой.
- **«Inbox»** — системная доска/колонка для задач, назначенных на пользователя или им созданных вне общих досок.


## Демо

<video src="./viedo.mp4" controls width="720"></video>

## Стек

| Слой | Технологии |
|---|---|
| Frontend | Vue 3, TypeScript, Vite, Nuxt UI, Tailwind CSS 4, Pinia, Vue Router, vue-draggable-plus |
| Backend | Go (Gin, GORM), gorilla/websocket, bcrypt |
| База данных | PostgreSQL 16 |
| Файлы | MinIO (S3 API) |
| Инфраструктура | Docker Compose, Nginx (обратный прокси) |

## Архитектура

```
Браузер ──▶ Nginx :8080
             ├── /api/  ──▶ backend (Go :8080) ──▶ PostgreSQL
             │                              └──▶ MinIO (вложения)
             ├── /ws    ──▶ backend (WebSocket, gorilla/websocket)
             └── /*     ──▶ frontend (Vite dev :5173, SPA)
```

Nginx проксирует API и WebSocket на бэкенд, остальное — на Vite-дев-сервер фронтенда. Для `/ws` настроен апгрейд соединения и увеличенные таймауты, чтобы realtime не отваливался через минуту.

### Backend

- **`internal/controllers`** — контроллеры Gin. Есть дженерик-`BaseController[T]` с общими CRUD-обработчиками: авторизация по сессии, запись аудита, ошибки в едином формате `{"error": ...}`.
- **`internal/models`** — модели GORM: `User`, `Session`, `View` (доска), `Group` (колонка), `Task`, `Comment`, `Access`, `Attachment`, `Audit`, `Template`. Базовые поля (id/created_by/updated_by) вынесены в `BaseModel`. Доступ к задачам/доскам проверяется SQL-скоупами (`AccessibleViews`, `AccessibleTasks`) — фильтрация идёт на уровне запросов, а не пост-проверок.
- **`internal/ws`** — WebSocket-хаб: карта соединений по `user_id`, личная рассылка (`SendTo`) с фильтром получателей (создатель и исполнитель карточки), ping/pong каждые 30 секунд, корректное закрытие мёртвых соединений. Origin проверяется по `WS_ALLOWED_ORIGIN`.
- **`internal/auth`** — проверка сессионной куки.
- Порядок карточек — `position float64`: вставка между соседями не требует перенумерации колонки; при дрейфе плотности вызывается `ReindexGroup`.

### Frontend

- **`src/api`** — `client.ts` (fetch-обёртка с куками и разбором ошибок), `ws.ts` (событийная шина WebSocket: `onWs(type, fn)`, переподключение с backoff).
- **`src/components`** — по папкам на сущность: `views` (список досок, доска с колонками, участники), `groups` (колонка с карточками и drag&drop), `tasks` (создание и карточка-модалка с табами «Описание / Комментарии / История», чек-лист, теги, вложения), `users` (логин/регистрация), `app` (общие: `CheckList`, `Markdown`-редактор, `Search`, `Page`, `Header`).
- **`src/stores`** — Pinia-стор авторизации (`fetchMe` / `login` / `register` / `logout`, id системной «Inbox»-доски).
- **`src/router`** — маршруты SPA: `/`, `/views/:id`, `/login`, `/register`.
- Типы сущностей лежат рядом с компонентами (`types.d.ts`), API отдаёт snake_case — типы совпадают с Go-моделями 1:1.

## Структура проекта

```
kanban/
├── backend/                    # Go: API-сервер
│   ├── internal/
│   │   ├── auth/               # проверка сессии из куки
│   │   ├── controllers/        # Gin-контроллеры (users, views, groups, tasks, ...)
│   │   ├── database/           # подключение к PostgreSQL
│   │   ├── models/             # модели GORM + скоупы доступа
│   │   └── ws/                 # WebSocket-хаб и handler
│   ├── Dockerfile
│   ├── entrypoint.sh           # go mod tidy + go run . (dev-режим)
│   ├── go.mod / go.sum
│   └── main.go                 # роутинг, миграции, запуск
├── frontend/                   # Vue 3 + Vite + Nuxt UI
│   ├── src/
│   │   ├── api/                # HTTP-клиент и WebSocket-шина
│   │   ├── assets/css/         # Tailwind + тема Nuxt UI
│   │   ├── components/         # app/, users/, views/, groups/, tasks/
│   │   ├── router/             # маршруты SPA
│   │   ├── stores/             # Pinia (auth)
│   │   ├── App.vue / main.ts
│   ├── Dockerfile
│   └── package.json
├── docker-compose.yml          # nginx + backend + frontend + db + minio
├── nginx.conf                  # проксирование /api, /ws и SPA
└── README.md
```

## Модель данных

| Сущность | Ключевые поля | Связи |
|---|---|---|
| User | email (uniq), name, password (bcrypt) | — |
| Session | user_id, expires_at | User |
| View (доска) | name | владелец — CreatedByID |
| Access | view_id + user_id (уникальная пара) | View, User |
| Group (колонка) | name, view_id | View |
| Task | title, description, group_id, executor_id, deadline, position, tags (jsonb), checklist (jsonb) | Group, Executor |
| Comment | task_id, comment | Task |
| Attachment | model_name, entity_id, file_name, storage_key, mime_type, size | полиморфная: Task |
| Audit | model_name, entity_id, action | — |
| Template | name, groups (jsonb — список имён колонок) | — |

Чек-лист хранится прямо в карточке как `jsonb`-массив `[{"text": "...", "done": false}]` — порядок пунктов сохраняется, дубликаты и пустые тексты отсекаются валидацией на бэкенде.

## API (основные эндпоинты)

Все маршруты под префиксом `/api`. Без авторизации доступны только `register` и `login`.

| Метод | Маршрут | Описание |
|---|---|---|
| POST | `/users` | регистрация |
| POST | `/users/login` | вход (логин или email) |
| POST | `/users/logout` | выход |
| GET | `/users/me` | текущий пользователь + id системной Inbox-доски |
| GET | `/users/search` | поиск пользователей по имени/email |
| GET/POST | `/views` | список досок пользователя / создание |
| GET/PUT/DELETE | `/views/:id` | доска: просмотр / редактирование / удаление |
| GET/POST | `/access` | участники доски: список / добавление |
| DELETE | `/access/:id` | удаление участника (только владелец) |
| GET/POST | `/groups` | колонки: список / создание |
| GET/PUT/DELETE | `/groups/:id` | колонка: просмотр / переименование / удаление |
| GET/POST | `/tasks` | список карточек по колонке / создание |
| GET/PUT/DELETE | `/tasks/:id` | карточка: просмотр / редактирование / удаление |
| PATCH | `/tasks/:id/move` | перемещение карточки (группа + prev_id/next_id) |
| GET | `/tasks/search` | поиск по карточкам |
| GET/POST | `/comments` | комментарии (по task_id) / создание |
| GET/POST | `/attachments/:model/:id` | вложения сущности: список / загрузка (multipart) |
| GET | `/attachments/download/:attId` | скачивание файла |
| DELETE | `/attachments/remove/:attId` | удаление вложения |
| GET | `/audit/:model_name/:entity_id` | история изменений сущности |
| GET/POST | `/templates` | список / создание шаблона |
| POST | `/templates/:id/view` | создать доску из шаблона |
| DELETE | `/templates/:id` | удалить шаблон |

Права: редактировать доску, колонки и состав карточек может владелец доски и её участники; галочки в чек-листе и комментарии — также участники; владельца доски удалить нельзя, в участники он не добавляется повторно.

## WebSocket

Подключение: `ws://<host>/ws` (после логина, по сессионной куке). События приходят в формате `{"type": "...", "payload": {...}}`:

| Тип | Когда | Что в payload |
|---|---|---|
| `task_moved` | перемещение карточки (внутри колонки и между колонками) | id карточки, старая/новая колонка и доска, позиция |
| `comment_created` | новый комментарий | создатель и исполнитель карточки получают комментарий в реальном времени |

Клиент подписывается через `onWs('task_moved', handler)` — одна шина на всё приложение, переподключение автоматическое.

## Запуск

### Через Docker Compose (рекомендуется)

```bash
cp .env.example .env   # или создай .env по шаблону ниже
docker compose up --build
```

Приложение: http://localhost:8080, веб-консоль MinIO: http://localhost:9001 (только для разработки).

Шаблон `.env`:

```
POSTGRES_USER=kanban
POSTGRES_PASSWORD=kanban
POSTGRES_DB=kanban
ADMIN_EMAIL=admin@example.com
ADMIN_NAME=Admin
MINIO_ROOT_USER=minioadmin
MINIO_ROOT_PASSWORD=minioadmin
S3_ENDPOINT=http://minio:9000
S3_BUCKET=kanban
S3_SECURE=No
WS_ALLOWED_ORIGIN=http://localhost:8080
```

При старте бэкенд сам создаёт таблицы (AutoMigrate), бакет S3 и админ-пользователя из `ADMIN_EMAIL`/`ADMIN_NAME`.

### Backend отдельно

```bash
cd backend
export DATABASE_URL="postgres://kanban:kanban@localhost:5432/kanban?sslmode=disable"
export PORT=8080
go run .
```

### Frontend отдельно

```bash
cd frontend
npm install
npm run dev   # http://localhost:5173, /api и /ws проксируются на бэкенд
```

## Тестирование

```bash
# backend
cd backend && go test ./...


# frontend: проверка типов и сборка
cd frontend && npm run build
```
