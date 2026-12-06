# REST API — Lab 8

Базовый URL: `http://localhost:8080`

Все ответы — в формате JSON (`Content-Type: application/json; charset=utf-8`).
Ошибки — единый формат:

    {
      "code": "not_found",
      "message": "пользователь с id=999 не найден",
      "details": { ... }        // опционально
    }

Коды ошибок:
- `invalid_json` — тело запроса не парсится как JSON
- `invalid_input` — поля не прошли валидацию
- `invalid_id` — id в URL не положительное целое
- `not_found` — ресурс не найден (404)
- `email_taken` — email уже занят (409)
- `internal_error` — ошибка сервера (500)

---

## GET /health

Проверка живости сервера.

**Ответ 200:**
    {"status":"ok"}

---

## GET /users

Список пользователей с пагинацией и фильтрацией.

**Query-параметры:**

| Параметр | Тип | По умолчанию | Описание |
|----------|-----|--------------|----------|
| `page` | int | 1 | Номер страницы (≥1) |
| `limit` | int | 10 | Размер страницы (1..100) |
| `name` | string | — | Фильтр по подстроке имени (LIKE) |
| `min_age` | int | — | Минимальный возраст |
| `max_age` | int | — | Максимальный возраст |

**Пример:**
    GET /users?page=1&limit=5&name=KA&min_age=18&max_age=100

**Ответ 200:**
    {
      "users": [
        {"id": 1, "name": "Alice", "email": "alice@example.com", "age": 30}
      ],
      "total": 1,
      "page": 1,
      "limit": 5
    }

- `total` — общее количество **с учётом фильтров**, но **без** пагинации.

---

## GET /users/{id}

Получить пользователя по ID.

**Path-параметры:**
- `id` (int, обязательный) — положительное целое

**Ответ 200:**
    {"id": 1, "name": "Alice", "email": "alice@example.com", "age": 30}

**Ошибки:**
- `400 invalid_id` — id не целое или ≤0
- `404 not_found` — пользователя с таким id нет

---

## POST /users

Создать пользователя.

**Тело запроса** (`Content-Type: application/json`):

    {
      "name": "Alice",
      "email": "alice@example.com",
      "age": 30
    }

| Поле | Тип | Обязательно | Ограничения |
|------|-----|-------------|-------------|
| `name` | string | да | непустое |
| `email` | string | да | валидный email |
| `age` | int | да | 0..150 |

**Ответ 201:**
    {"id": 1, "name": "Alice", "email": "alice@example.com", "age": 30}

**Ошибки:**
- `400 invalid_json` — тело не JSON
- `400 invalid_input` — поле не прошло валидацию (см. `details.field`)
- `409 email_taken` — email уже используется

---

## PUT /users/{id}

Полностью обновить пользователя.

**Path-параметры:**
- `id` (int, обязательный)

**Тело запроса** — те же поля, что у POST.

**Ответ 200:**
    {"id": 1, "name": "Alice P.", "email": "alice@example.com", "age": 31}

**Ошибки:**
- `400 invalid_id`, `400 invalid_json`, `400 invalid_input`
- `404 not_found` — пользователя нет
- `409 email_taken` — email занят другим

---

## DELETE /users/{id}

Удалить пользователя.

**Path-параметры:**
- `id` (int, обязательный)

**Ответ 204:** тело пустое.

**Ошибки:**
- `400 invalid_id`
- `404 not_found`

---

## Примеры curl (PowerShell)

**Создать:**
    curl.exe -X POST http://localhost:8080/users `
      -H "Content-Type: application/json" `
      --data-binary "@new_user.json"

где `new_user.json`:
    {"name":"Алиса","email":"alice@example.com","age":30}

**Список с фильтром:**
    curl.exe "http://localhost:8080/users?page=1&limit=5&name=Али"

**Получить одного:**
    curl.exe http://localhost:8080/users/1

**Обновить:**
    curl.exe -X PUT http://localhost:8080/users/1 `
      -H "Content-Type: application/json" `
      --data-binary "@upd.json"

**Удалить:**
    curl.exe -X DELETE http://localhost:8080/users/1 -i

> **Почему через файл:** в Windows PowerShell прямая передача JSON в `-d`
> ломается из-за особенностей экранирования. `--data-binary @file.json`
> обходит проблему.