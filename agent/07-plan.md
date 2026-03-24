# План реализации: модель Photo

## Контекст

Java-модель `photo` трансформируется в Go. Связь: `photo.product_id = products.id` (без FK-ограничения). Бинарный файл хранится прямо в БД.

---

## Шаг 1 — Миграция БД (`migrations/003_create_photos.sql`)

```sql
CREATE TABLE IF NOT EXISTS photos (
    id         BIGSERIAL    PRIMARY KEY,
    product_id INTEGER      NOT NULL,
    user_id    INTEGER      NOT NULL,
    file_name  VARCHAR(255) NOT NULL,
    file_data  BYTEA        NOT NULL,
    is_main    BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_photos_product_user
    ON photos (product_id, user_id);
```

Поле `file` из Java-модели разбивается на два:
- `file_name` (VARCHAR) — имя файла
- `file_data` (BYTEA) — бинарное содержимое

---

## Шаг 2 — Go-модель (`internal/model/photo.go`)

```go
package model

type Photo struct {
    ID        int64  `db:"id"`
    ProductID int32  `db:"product_id"`
    UserID    int32  `db:"user_id"`
    FileName  string `db:"file_name"`
    FileData  []byte `db:"file_data"`
    IsMain    bool   `db:"is_main"`
}
```

---

## Шаг 3 — Репозиторий (`internal/repository/photo_repository.go`)

Следует паттерну `comment_repository.go`:
- Структура `PhotoRepository` с полем `*pgxpool.Pool`
- Конструктор `NewPhotoRepository(pool *pgxpool.Pool) *PhotoRepository`
- Приватная функция `scanPhoto(s scanner) (*model.Photo, error)`
- Приватный хелпер `collectPhotos(rows pgx.Rows, op string) ([]model.Photo, error)`

Методы:

| Метод | SQL | Описание |
|---|---|---|
| `Create(ctx, photo)` | `INSERT ... RETURNING *` | Возвращает `*model.Photo` |
| `GetByID(ctx, id)` | `SELECT WHERE id=$1` | `pgx.ErrNoRows` если не найден |
| `List(ctx)` | `SELECT ORDER BY id` | `[]model.Photo` |
| `ListByProductID(ctx, productID)` | `SELECT WHERE product_id=$1 ORDER BY id` | `[]model.Photo` |
| `Update(ctx, id, photo)` | `UPDATE ... WHERE id=$N RETURNING *` | `pgx.ErrNoRows` если не найден |
| `Delete(ctx, id)` | `DELETE WHERE id=$1` | Проверяет `RowsAffected` |

---

## Шаг 4 — Тесты репозитория (`internal/repository/photo_repository_test.go`)

Build tag: `//go:build integration`

Покрытие:
- `TestPhotoRepository_Create`
- `TestPhotoRepository_GetByID`
- `TestPhotoRepository_GetByID_NotFound`
- `TestPhotoRepository_List`
- `TestPhotoRepository_ListByProductID`
- `TestPhotoRepository_Update`
- `TestPhotoRepository_Update_NotFound`
- `TestPhotoRepository_Delete`
- `TestPhotoRepository_Delete_NotFound`

---

## Шаг 5 — HTTP-хендлер (`internal/http/handler/photo.go`)

Следует паттерну `comment.go`:

```go
type PhotoStore interface {
    Create(ctx, *model.Photo) (*model.Photo, error)
    GetByID(ctx, int64) (*model.Photo, error)
    List(ctx) ([]model.Photo, error)
    ListByProductID(ctx, int32) ([]model.Photo, error)
    Update(ctx, int64, *model.Photo) (*model.Photo, error)
    Delete(ctx, int64) error
}
```

Приватная структура `photoRequest` для декодирования JSON (без `id`, без `file_data` — файл передаётся через multipart).

Маршруты (будут добавлены в роутер):

| Метод | Путь | Хендлер |
|---|---|---|
| `POST` | `/photos` | `ph.Create` |
| `GET` | `/photos` | `ph.List` |
| `GET` | `/photos/{id}` | `ph.GetByID` |
| `PUT` | `/photos/{id}` | `ph.Update` |
| `DELETE` | `/photos/{id}` | `ph.Delete` |
| `GET` | `/products/{id}/photos` | `ph.ListByProduct` |

> Загрузка файла реализуется через `multipart/form-data`. Поля формы: `product_id`, `user_id`, `is_main`, `file` (бинарный файл). При скачивании (`GET /photos/{id}`) возвращается JSON с `file_data` в base64.

---

## Шаг 6 — Тесты хендлера (`internal/http/handler/photo_test.go`)

Mock-реализация `PhotoStore`. Покрытие:
- `TestPhotoHandler_Create`
- `TestPhotoHandler_GetByID`
- `TestPhotoHandler_GetByID_NotFound`
- `TestPhotoHandler_List`
- `TestPhotoHandler_Update`
- `TestPhotoHandler_Delete`

---

## Шаг 7 — Обновление роутера и сервера

- `internal/http/server.go`: добавить поле `photoStore PhotoStore` и параметр в `NewServer`.
- `internal/http/router.go`: зарегистрировать маршруты из Шага 5.
- `cmd/choice/main.go`: инициализировать `PhotoRepository` и передать в `NewServer`.

---

## Шаг 8 — Обновление Swagger (`swagger.yaml`)

Добавить новую группу тегов `photos`.

Схемы:
- `Photo`: `id`, `product_id`, `user_id`, `file_name`, `file_data` (string/byte, base64), `is_main`
- `PhotoRequest`: без `id`, без `file_data` (multipart)
- `PhotoUpload`: описание multipart/form-data запроса

Добавить все 6 маршрутов с полными описаниями запросов и ответов (200, 201, 400, 404, 500).

---

## Порядок выполнения

1. `migrations/003_create_photos.sql`
2. `internal/model/photo.go`
3. `internal/repository/photo_repository.go`
4. `internal/repository/photo_repository_test.go`
5. `internal/http/handler/photo.go`
6. `internal/http/handler/photo_test.go`
7. `internal/http/server.go` + `router.go` + `cmd/choice/main.go`
8. `swagger.yaml`
