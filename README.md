# Blog API

REST API для блог-платформы на Go с JWT-аутентификацией, PostgreSQL и слоевой архитектурой.

## Используемые технологии

- **Go 1.21+** — основной язык разработки
- **PostgreSQL 15** — база данных
- **Docker / Docker Compose** — запуск БД
- **go-chi/chi** — HTTP-маршрутизатор
- **golang-jwt/jwt** — работа с JWT-токенами
- **bcrypt** — хеширование паролей
- **godotenv** — загрузка переменных окружения

## Структура проекта

```
blog-api/
├── cmd/api/              # Точка входа приложения
│   └── main.go
├── internal/             # Внутренние пакеты
│   ├── model/            # Модели данных, DTO, валидация
│   ├── handler/          # HTTP-хендлеры (разбор запросов, статус-коды)
│   ├── service/          # Бизнес-логика (валидация, права, обогащение DTO)
│   ├── repository/       # Работа с БД (SQL-запросы, доменные ошибки)
│   └── middleware/       # HTTP middleware (JWT, логирование, CORS, recovery)
├── pkg/                  # Переиспользуемые пакеты
│   ├── auth/             # JWT-менеджер и хеширование паролей
│   └── database/         # Подключение к PostgreSQL и миграции
├── migrations/           # SQL-миграции (справочная копия)
├── docker-compose.yml    # PostgreSQL и Adminer
├── .env.example          # Пример переменных окружения
├── Makefile              # Команды для сборки и запуска
├── go.mod / go.sum
└── README.md
```

## Архитектура

Проект построен по слоевой архитектуре Handler → Service → Repository:

```
HTTP Request → [Logger → Recovery → CORS] → Router
                                              ├── Public endpoints → Handler → Service → Repository → PostgreSQL
                                              └── [RequireAuth] → Protected endpoints → Handler → Service → Repository → PostgreSQL
```

- **Handler** — принимает HTTP-запросы, декодирует JSON, делегирует сервису, маппит ошибки в HTTP-коды
- **Service** — бизнес-логика, валидация DTO, проверка прав доступа, обогащение ответов данными автора
- **Repository** — параметризованные SQL-запросы, обработка `sql.ErrNoRows`, доменные ошибки

Middleware подключены глобально через `router.Use()`:
- `Logger` — логирует метод, путь, IP, статус-код и время выполнения
- `Recovery` — перехватывает паники и возвращает 500
- `CORS` — устанавливает CORS-заголовки, обрабатывает preflight

`RequireAuth` подключен только к защищённой группе маршрутов через `router.Group()`.

### Обработка ошибок

Ошибки классифицируются на уровне сервиса:
- `ValidationError` — ошибки валидации ввода → **400 Bad Request**
- Доменные sentinel-ошибки (`ErrPostNotFound`, `ErrForbidden`, и т.д.) → **404 / 403 / 409**
- Все прочие ошибки (БД, инфраструктура) → **500 Internal Server Error** с нейтральным сообщением (детали в логах, не утекают клиенту)

### Миграции

Единственный источник истины — функция `database.Migrate()`, вызываемая при старте приложения. SQL-файл в `migrations/` — справочная копия схемы. Docker-compose **не** монтирует миграции в `docker-entrypoint-initdb.d`, чтобы избежать дублирования.

## Быстрый старт

### 1. Подготовка окружения

```bash
cp .env.example .env
docker-compose up -d
go mod download
```

### 2. Запуск приложения

```bash
go run cmd/api/main.go
```

Сервер запустится на `http://localhost:8080`. Миграции выполнятся автоматически.

### 3. Запуск тестов

```bash
go test ./... -v
```

### 4. Проверка работоспособности

```bash
curl http://localhost:8080/api/health
```

Ответ: `{"service":"blog-api","status":"ok"}`

## API Эндпоинты

### Публичные (без аутентификации)

| Метод | URL | Описание | Статус |
|-------|-----|----------|--------|
| GET | `/api/health` | Проверка состояния сервиса | 200 |
| POST | `/api/register` | Регистрация пользователя | 201 / 409 |
| POST | `/api/login` | Вход пользователя | 200 / 401 |
| GET | `/api/posts?limit=10&offset=0` | Список постов с пагинацией | 200 |
| GET | `/api/posts/{id}` | Получить пост по ID | 200 / 404 |
| GET | `/api/posts/{id}/comments?limit=20&offset=0` | Комментарии к посту | 200 / 404 |

### Защищённые (заголовок `Authorization: Bearer <token>`)

| Метод | URL | Описание | Статус |
|-------|-----|----------|--------|
| POST | `/api/posts` | Создать пост | 201 / 400 |
| PUT | `/api/posts/{id}` | Обновить пост (только автор) | 200 / 403 / 404 |
| DELETE | `/api/posts/{id}` | Удалить пост (только автор) | 204 / 403 / 404 |
| POST | `/api/posts/{id}/comments` | Добавить комментарий к посту | 201 / 400 / 404 |

### Формат ответов

Посты и комментарии возвращаются с вложенным объектом автора:

```json
{
  "id": 1,
  "title": "My Post",
  "content": "Hello world",
  "author": {
    "id": 1,
    "username": "alice",
    "email": "alice@example.com",
    "created_at": "2026-03-01T12:00:00Z"
  },
  "created_at": "2026-03-01T12:00:00Z",
  "updated_at": "2026-03-01T12:00:00Z"
}
```

Ошибки возвращаются в едином формате:

```json
{"error": "описание ошибки"}
```

## Примеры запросов

### Регистрация

```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","email":"alice@example.com","password":"password123"}'
```

### Вход

```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"password123"}'
```

### Создание поста

```bash
curl -X POST http://localhost:8080/api/posts \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Мой пост","content":"Содержание поста"}'
```

### Получение списка постов

```bash
curl "http://localhost:8080/api/posts?limit=10&offset=0"
```

### Обновление поста (только автор)

```bash
curl -X PUT http://localhost:8080/api/posts/1 \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Новый заголовок","content":"Новое содержание"}'
```

### Удаление поста (только автор)

```bash
curl -X DELETE http://localhost:8080/api/posts/1 \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### Добавление комментария

```bash
curl -X POST http://localhost:8080/api/posts/1/comments \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"content":"Отличный пост!"}'
```

### Получение комментариев

```bash
curl "http://localhost:8080/api/posts/1/comments?limit=20&offset=0"
```

## Переменные окружения

| Переменная | Описание | По умолчанию |
|-----------|----------|-------------|
| `SERVER_HOST` | Хост сервера | `localhost` |
| `SERVER_PORT` | Порт сервера | `8080` |
| `DB_HOST` | Хост PostgreSQL | `localhost` |
| `DB_PORT` | Порт PostgreSQL | `5432` |
| `DB_USER` | Пользователь БД | `bloguser` |
| `DB_PASSWORD` | Пароль БД | `blogpassword` |
| `DB_NAME` | Имя базы данных | `blogdb` |
| `DB_SSLMODE` | SSL-режим PostgreSQL | `disable` |
| `JWT_SECRET` | Секретный ключ JWT | (при дефолте выводится предупреждение) |
| `JWT_EXPIRY_HOURS` | Время жизни токена (часы) | `24` |

## Полезные команды

```bash
go run cmd/api/main.go          # Запуск
go test ./... -v                 # Тесты
go fmt ./...                     # Форматирование
go vet ./...                     # Статический анализ
docker-compose up -d             # Запустить PostgreSQL
docker-compose down -v           # Остановить и удалить данные
```

## Коды ответов

| Код | Описание |
|-----|----------|
| 200 | Успешный запрос |
| 201 | Ресурс создан |
| 204 | Ресурс удалён |
| 400 | Невалидные данные (ошибка валидации) |
| 401 | Не авторизован (нет/невалидный токен) |
| 403 | Доступ запрещён (не автор ресурса) |
| 404 | Ресурс не найден |
| 409 | Конфликт (пользователь уже существует) |
| 500 | Внутренняя ошибка сервера |
