# План реализации: модель Comment

## Архитектурные решения
- Следуем тем же слоям, что и для `Product`: model → repository → handler → router.
- `CommentStore` — интерфейс на стороне потребителя (handler), не в репозитории.
- Связь `comment.product_id → products.id` реализуется на уровне запросов; внешний ключ в БД не создаётся.
- Добавляем эндпоинт `GET /products/{id}/comments` для выборки комментариев по продукту.
- Сигнатуру `NewServer` расширяем вторым параметром `CommentStore`.

## Шаги

### 1. Миграция — `migrations/002_create_comments.sql`
- Таблица `comments(id, user_id, product_id, comment, created_at, updated_at)`.
- Индекс по `product_id` для быстрой выборки.
- FK не создаём.

### 2. Модель — `internal/model/comment.go`
```
Comment {
    ID        int64  `db:"id"`
    UserID    int32  `db:"user_id"`
    ProductID int64  `db:"product_id"`   // int64 — BIGSERIAL в products
    Comment   string `db:"comment"`
}
```

### 3. Репозиторий — `internal/repository/comment_repository.go`
Методы: `Create`, `GetByID`, `List`, `ListByProductID`, `Update`, `Delete`.
Паттерн `scanComment` — аналогично `scanProduct`.

### 4. Хендлер — `internal/http/handler/comment.go`
- Интерфейс `CommentStore` (consumer-side).
- `CommentHandler` с методами: `Create`, `List`, `GetByID`, `ListByProduct`, `Update`, `Delete`.
- Маппинг ошибок: `pgx.ErrNoRows` → 404, decode error → 400, остальное → 500.

### 5. Роутер — `internal/http/router.go`
Добавляем маршруты:
```
POST   /comments
GET    /comments
GET    /comments/{id}
PUT    /comments/{id}
DELETE /comments/{id}
GET    /products/{id}/comments
```

### 6. Сервер + main — `internal/http/server.go`, `cmd/choice/main.go`
- `NewServer` принимает оба хранилища.
- `main.go` создаёт `CommentRepository` и передаёт в сервер.

### 7. Тесты
- `internal/http/handler/comment_test.go` — unit-тесты через `mockCommentStore`.
- `internal/repository/comment_repository_test.go` — интеграционные тесты (`//go:build integration`).

### 8. Swagger — `swagger.yaml`
- Добавляем секцию `tags` с группами `health`, `products`, `comments`.
- Проставляем тег каждому эндпоинту.
- Добавляем схемы `Comment`, `CommentRequest`.
- Описываем новые пути для comments.
