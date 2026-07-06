# AGENTS.md

## Роль агента в цьому репозиторії

**Моя задача — лише аналізувати код і писати `.md` файли.**

- ✅ Читати та аналізувати код, шукати помилки, пропонувати покращення.
- ✅ Створювати й редагувати документацію (`.md`).
- ❌ НЕ змінювати `.go` та інший код проєкту без явного окремого запиту.
- ❌ НЕ додавати/видаляти залежності, не чіпати конфіги (`go.mod`, `compose.yaml`, `.air.toml`), якщо про це не попросили.

Якщо потрібна зміна коду — описую її в md/відповіді, а не редагую сам.

## Про проєкт

Навчальний CRUD-сервіс на Go.

- **Стек:** Go 1.26, [gin](https://github.com/gin-gonic/gin), in-memory сховище (`map`).
- **Домен:** `User` (`id`, `name`, `email`).
- **Точка входу:** `cmd/api` (див. `.air.toml` → `go build -o ./tmp/main ./cmd/api`).
- **Запуск (dev):** `docker compose up` (образ `cosmtrek/air`, hot-reload) або `air`.
- **Порт:** `:8080`.

### Структура
```
cmd/api/main.go      — HTTP-сервер (gin), роути /users
cmd/worker/main.go   — заглушка (// Todo)
internal/user/
  handler.go         — gin-хендлери CRUD
  store.go           — in-memory сховище (map[int]User)
  model.go           — User, UserInput
main.go              — дубль cmd/api/main.go (застарілий)
http-tests/          — .http інтеграційні тести (JetBrains HTTP client)
```

### Роути
| Метод  | Шлях          | Дія                    |
|--------|---------------|------------------------|
| POST   | `/users`      | створити               |
| GET    | `/users`      | список                 |
| GET    | `/users/:id`  | один                   |
| PUT    | `/users/:id`  | оновити (повна заміна)  |
| DELETE | `/users/:id`  | видалити               |
