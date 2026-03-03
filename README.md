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
│   ├── model/            # Модели данных и валидация
│   ├── handler/          # HTTP-хендлеры
│   ├── service/          # Бизнес-логика
│   ├── repository/       # Работа с БД (SQL-запросы)
│   └── middleware/       # HTTP middleware (JWT, логирование, CORS)
├── pkg/                  # Переиспользуемые пакеты
│   ├── auth/             # JWT-менеджер и хеширование паролей
│   └── database/         # Подключение к PostgreSQL и миграции
├── migrations/           # SQL-миграции
├── docker-compose.yml    # PostgreSQL и Adminer
├── .env.example          # Пример переменных окружения
├── .env                  # Конфигурация (не коммитить)
├── Makefile              # Команды для сборки и запуска
├── go.mod
├── go.sum
└── README.md
```

## Архитектура

Проект построен по слоевой архитектуре:

```
HTTP Request → Middleware → Handler → Service → Repository → PostgreSQL
```

- **Handler** — принимает HTTP-запросы, декодирует JSON, вызывает сервис, отдаёт ответ
- **Service** — бизнес-логика, валидация, проверка прав доступа
- **Repository** — SQL-запросы к базе данных

## Быстрый старт

### 1. Подготовка окружения

```bash
# Создать конфигурацию
cp .env.example .env

# Запустить PostgreSQL через Docker
docker-compose up -d

# Установить зависимости
go mod download
```

### 2. Запуск приложения

```bash
go run cmd/api/main.go
```

Сервер запустится на `http://localhost:8080`. Миграции базы данных выполнятся автоматически при старте.

### 3. Проверка работоспособности

```bash
curl http://localhost:8080/api/health
```

Ожидаемый ответ: `{"status":"ok","service":"blog-api"}`

## API Эндпоинты

### Публичные (без аутентификации)

| Метод | URL | Описание |
|-------|-----|----------|
| GET | `/api/health` | Проверка состояния сервиса |
| POST | `/api/register` | Регистрация пользователя |
| POST | `/api/login` | Вход пользователя |
| GET | `/api/posts` | Список постов (пагинация: `?limit=10&offset=0`) |
| GET | `/api/posts/{id}` | Получить пост по ID |
| GET | `/api/posts/{id}/comments` | Комментарии к посту |

### Защищённые (требуют JWT в заголовке `Authorization: Bearer <token>`)

| Метод | URL | Описание |
|-------|-----|----------|
| POST | `/api/posts` | Создать пост |
| PUT | `/api/posts/{id}` | Обновить пост (только автор) |
| DELETE | `/api/posts/{id}` | Удалить пост (только автор) |
| POST | `/api/posts/{id}/comments` | Добавить комментарий к посту |

## Примеры запросов

### Регистрация

```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"password123"}'
```

Ответ (201 Created):
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_at": "2026-03-02T12:00:00Z",
  "user": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "created_at": "2026-03-01T12:00:00Z"
  }
}
```

### Вход

```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```

### Создание поста

```bash
curl -X POST http://localhost:8080/api/posts \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Мой первый пост","content":"Содержание поста"}'
```

### Получение списка постов с пагинацией

```bash
curl "http://localhost:8080/api/posts?limit=10&offset=0"
```

### Обновление поста (только автор)

```bash
curl -X PUT http://localhost:8080/api/posts/1 \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Обновлённый заголовок","content":"Обновлённое содержание"}'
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

### Получение комментариев к посту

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
| `JWT_SECRET` | Секретный ключ JWT | — |
| `JWT_EXPIRY_HOURS` | Время жизни токена (часы) | `24` |

## Полезные команды

```bash
# Запуск
go run cmd/api/main.go

# Сборка
go build -o build/blog-api cmd/api/main.go

# Тесты
go test ./...

# Форматирование
go fmt ./...

# Проверка кода
go vet ./...

# Docker
docker-compose up -d      # Запустить PostgreSQL
docker-compose down        # Остановить
docker-compose logs -f     # Логи
```

## Коды ответов

| Код | Описание |
|-----|----------|
| 200 | Успешный запрос |
| 201 | Ресурс создан |
| 204 | Ресурс удалён |
| 400 | Невалидные данные |
| 401 | Не авторизован |
| 403 | Доступ запрещён (не автор) |
| 404 | Ресурс не найден |
| 409 | Конфликт (пользователь уже существует) |
| 500 | Внутренняя ошибка сервера |
