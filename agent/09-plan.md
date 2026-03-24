# Plan: Zap Logger в хендлеры

## Затрагиваемые файлы

- `cmd/choice/main.go` — инициализация zap.Logger, передача в NewServer
- `internal/http/server.go` — принять `*zap.Logger` в NewServer
- `internal/http/router.go` — принять `*zap.Logger` в newRouter, передать в конструкторы хендлеров
- `internal/http/handler/helpers.go` — рефакторинг `parseID`
- `internal/http/handler/product.go` — поле логгера, обёртка ошибок, логирование
- `internal/http/handler/comment.go` — поле логгера, обёртка ошибок, логирование
- `internal/http/handler/photo.go` — поле логгера, обёртка ошибок, логирование

## Шаги реализации

### 1. Добавить зависимость

```
go get go.uber.org/zap
```

### 2. Рефакторинг `parseID` в `helpers.go`

Текущая сигнатура вызывает `respondError` сама — логгер недоступен. Изменить на возврат ошибки:

```go
// было
func parseID(w http.ResponseWriter, r *http.Request) (int64, bool)

// стало
func parseID(r *http.Request) (int64, error)
// внутри: return 0, fmt.Errorf("parse id %q: %w", raw, err)
```

Все три хендлера (product, comment, photo) обновляют вызов `parseID` и сами вызывают `respondError` + логируют.

### 3. Добавить `*zap.Logger` в каждый Handler-struct

Пример для `ProductHandler` (аналогично Comment и Photo):

```go
type ProductHandler struct {
    store  ProductStore
    logger *zap.Logger
}

func NewProductHandler(store ProductStore, logger *zap.Logger) *ProductHandler {
    return &ProductHandler{store: store, logger: logger}
}
```

### 4. Паттерн обработки ошибок в хендлерах

Каждый блок ошибки оборачивает контекстом и логирует:

```go
created, err := h.store.Create(r.Context(), p)
if err != nil {
    err = fmt.Errorf("create product: %w", err)
    h.logger.Error("failed to create product",
        zap.Error(err),
        zap.String("method", r.Method),
        zap.String("path", r.URL.Path),
    )
    respondError(w, http.StatusInternalServerError, "failed to create product")
    return
}
```

Для `pgx.ErrNoRows` (404) — тоже логируем ERROR с `zap.Int64("id", id)`.

### 5. Пробросить логгер через стек

`router.go` — принять `*zap.Logger`, передать в конструкторы:

```go
func newRouter(productStore handler.ProductStore, commentStore handler.CommentStore,
    photoStore handler.PhotoStore, logger *zap.Logger) http.Handler
```

`server.go` — аналогично:

```go
func NewServer(addr string, productStore handler.ProductStore,
    commentStore handler.CommentStore, photoStore handler.PhotoStore,
    logger *zap.Logger) *Server
```

### 6. `main.go` — заменить `log.New` на zap

```go
logger, err := zap.NewProduction()
if err != nil {
    log.Fatalf("init logger: %v", err)
}
defer logger.Sync()
```

Все вызовы `logger.Fatalf/Printf/Println` заменить на `logger.Fatal/Info/Error` с zap-полями. Передать в `httpserver.NewServer(..., logger)`.

## Архитектура потока логгера

```
main.go (zap.NewProduction())
  └─► NewServer(logger)
        └─► newRouter(logger)
              ├─► NewProductHandler(store, logger)
              ├─► NewCommentHandler(store, logger)
              └─► NewPhotoHandler(store, logger)
                    └─► h.logger.Error(...) при каждой ошибке
```
