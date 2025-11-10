# Users Rewards Service

Сервис для управления пользователями
Реализован на **Go (Fiber + PostgreSQL + pgxpool + Goose + JWT)** с чистой архитектурой.

---

## Архитектура

- **Fiber** — HTTP-сервер  
- **PostgreSQL** — хранилище данных  
- **pgxpool** — пул соединений с БД  
- **Goose** — миграции  
- **JWT** — авторизация через middleware  
- **Docker Compose** — контейнеризация всех сервисов  

---

## Структура проекта

```
users/
├── cmd/
│   ├── app/          # main приложение
│   └── jwtgen/       # утилита для генерации токенов
├── db/
│   └── migrations/   # миграции БД (goose)
├── internal/
│   ├── app/          # инициализация приложения
│   ├── apperr/       # централизованные ошибки
│   ├── config/       # конфигурация
│   ├── models/       # доменные сущности и DTO
│   ├── repository/   # слой доступа к БД
│   │   └── postgres/
│   ├── transport/    # HTTP-слой
│   │   └── http/
│   └── usecase/      # бизнес-логика
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
└── README.md
```

---

## Запуск проекта

### 1. Через Docker Compose

```bash
make docker-up
```

После сборки сервис доступен на:
```
http://localhost:8080
```

Проверить работоспособность:
```bash
curl http://localhost:8080/health
```

---

### 2. Локальный запуск (без контейнеров)

1. Настроить переменные окружения:
   ```bash
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=user
   export DB_PASSWORD=password
   export DB_NAME=users_db
   export JWT_SECRET=supersecret
   export JWT_ISSUER=users-rewards
   ```

2. Применить миграции:
   ```bash
   make migrate-up
   ```

3. Запустить сервер:
   ```bash
   make run
   ```

---

## API

### Авторизация

Все маршруты, кроме `/health`, требуют заголовок:
```
Authorization: Bearer <jwt_token>
```

JWT можно сгенерировать:
```bash
make jwt
```

---

### Эндпоинты

| Метод | Путь | Описание |
|--------|------|-----------|
| `GET` | `/health` | Проверка состояния сервера |
| `GET` | `/api/users/:id/status` | Получить состояние пользователя |
| `GET` | `/api/users/leaderboard` | Таблица лидеров |
| `POST` | `/api/users/:id/task/complete` | Завершить задание |
| `POST` | `/api/users/:id/referrer` | Установить реферера |

---

### Пример запроса

**POST** `/api/users/1/task/complete`
```json
{
  "task_code": "subscribe_telegram"
}
```

Ответ:
```json
{ "status": "ok" }
```

---

## Примеры Postman-запросов

1. **Healthcheck**
   - Method: GET
   - URL: `http://localhost:8080/health`

2. **Get user status**
   - Method: GET
   - URL: `http://localhost:8080/api/users/1/status`
   - Headers: `Authorization: Bearer <token>`

3. **Complete task**
   - Method: POST
   - URL: `http://localhost:8080/api/users/1/task/complete`
   - Body: `{ "task_code": "subscribe_telegram" }`
   - Headers: `Authorization: Bearer <token>`

4. **Set referrer**
   - Method: POST
   - URL: `http://localhost:8080/api/users/2/referrer`
   - Body: `{ "referrer_id": 1 }`
   - Headers: `Authorization: Bearer <token>`

5. **Leaderboard**
   - Method: GET
   - URL: `http://localhost:8080/api/users/leaderboard`
   - Headers: `Authorization: Bearer <token>`

---

## Makefile

| Команда | Действие |
|----------|-----------|
| `make run` | Запуск сервера |
| `make jwt` | Генерация токена |
| `make migrate-up` | Применить миграции |
| `make migrate-down` | Откатить миграции |
| `make docker-up` | Собрать и запустить контейнеры |
| `make docker-down` | Остановить контейнеры |
| `make tidy` | Привести зависимости в порядок |
| `make fmt` | Форматировать код |
| `make test` | Запустить тесты |

---

## Требования

- Go >= 1.25
- Docker + Docker Compose
- PostgreSQL >= 16
- goose (`go install github.com/pressly/goose/v3/cmd/goose@latest`)

---

## Лицензия

MIT License
