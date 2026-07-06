# pet-go-crud

Навчальний CRUD-сервіс на **Go + Gin** з in-memory сховищем. Домен — `User`.

## Стек

- Go 1.26
- [gin-gonic/gin](https://github.com/gin-gonic/gin) — HTTP-роутер
- In-memory сховище (`map[int]User`)
- [air](https://github.com/air-verse/air) — hot-reload у dev
- Docker Compose

## Структура

```
cmd/api/main.go      HTTP-сервер (gin), роути /users
cmd/worker/main.go   заглушка воркера (// Todo)
internal/user/
  handler.go         gin-хендлери CRUD
  store.go           in-memory сховище
  model.go           User, UserInput
http-tests/          .http інтеграційні тести (JetBrains HTTP client)
```

## Запуск

### Docker Compose (з hot-reload)

```bash
docker compose up
```

Сервіс підніметься на `http://localhost:8080`.

### Локально

```bash
# одноразово
go run ./cmd/api

# або з hot-reload
air
```

## API

Базовий шлях: `http://localhost:8080`

| Метод  | Шлях          | Опис                       | Успіх |
|--------|---------------|----------------------------|-------|
| POST   | `/users`      | Створити користувача       | `201` |
| GET    | `/users`      | Список користувачів        | `200` |
| GET    | `/users/:id`  | Отримати одного            | `200` |
| PUT    | `/users/:id`  | Оновити (повна заміна)     | `200` |
| DELETE | `/users/:id`  | Видалити                   | `204` |

### Модель

```json
{
  "id": 1,
  "name": "Ada Lovelace",
  "email": "ada@example.com"
}
```

`name` — обовʼязкове; `email` — обовʼязкове й має бути валідним email (`binding:"required,email"`).

### Приклади

```bash
# створити
curl -X POST http://localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Ada","email":"ada@example.com"}'

# список
curl http://localhost:8080/users

# один
curl http://localhost:8080/users/1

# оновити
curl -X PUT http://localhost:8080/users/1 \
  -H 'Content-Type: application/json' \
  -d '{"name":"Ada L.","email":"ada.l@example.com"}'

# видалити
curl -X DELETE http://localhost:8080/users/1
```

## Тести

У `http-tests/scratch_1.http` — набір інтеграційних запитів для JetBrains HTTP client
(створення → читання → оновлення → видалення з перевірками статусів).

## Обмеження

Навчальний проєкт: дані зберігаються **в памʼяті** й губляться при перезапуску.
Відомі напрямки для покращення описані під час код-рев'ю (конкурентність сховища,
graceful shutdown, unit-тести тощо).

## Ліцензія

Для навчальних цілей.

# TODO 

- Tests