# План реализации: CRUD хендлеры для Product

## Контекст проекта

- **Стек**: Go 1.25, `net/http` (без внешнего роутера), `pgx/v5`
- **Уже есть**: `model.Product`, `repository.ProductRepository` с полным CRUD
- **Роутер поддерживает** pattern `{id}` (Go 1.22+, у нас 1.25)

---

## Шаги реализации

### 1. Создать интерфейс `ProductStore` в пакете handler
**Файл**: `internal/http/handler/product.go`

Интерфейс описывается на стороне потребителя (handler), а не реализации:
```go
type ProductStore interface {
    Create(ctx context.Context, p model.Product) (*model.Product, error)
    GetByID(ctx context.Context, id int64) (*model.Product, error)
    List(ctx context.Context) ([]model.Product, error)
    Update(ctx context.Context, p model.Product) (*model.Product, error)
    Delete(ctx context.Context, id int64) error
}
```

### 2. Реализовать `ProductHandler` с CRUD-методами
**Файл**: `internal/http/handler/product.go`

Структура `ProductHandler` хранит `ProductStore`. Методы:
| Метод HTTP | Путь            | Хендлер          | Описание            |
|------------|-----------------|------------------|---------------------|
| `POST`     | `/products`     | `Create`         | Создать продукт     |
| `GET`      | `/products`     | `List`           | Список продуктов    |
| `GET`      | `/products/{id}`| `GetByID`        | Получить по ID      |
| `PUT`      | `/products/{id}`| `Update`         | Обновить продукт    |
| `DELETE`   | `/products/{id}`| `Delete`         | Удалить продукт     |

Вспомогательная функция `writeJSON` / `respondError` — вынести в `internal/http/handler/helpers.go`.

Коды ответов:
- `201 Created` — Create
- `200 OK` — List, GetByID, Update
- `204 No Content` — Delete
- `400 Bad Request` — невалидный JSON / ID
- `404 Not Found` — `pgx.ErrNoRows`
- `405 Method Not Allowed` — неверный метод
- `500 Internal Server Error` — прочие ошибки

### 3. Обновить `router.go`
**Файл**: `internal/http/router.go`

`newRouter` принимает `ProductStore`:
```go
func newRouter(store handler.ProductStore) http.Handler
```
Регистрирует маршруты:
```go
ph := handler.NewProductHandler(store)
mux.HandleFunc("POST /products", ph.Create)
mux.HandleFunc("GET /products", ph.List)
mux.HandleFunc("GET /products/{id}", ph.GetByID)
mux.HandleFunc("PUT /products/{id}", ph.Update)
mux.HandleFunc("DELETE /products/{id}", ph.Delete)
```

### 4. Обновить `server.go`
**Файл**: `internal/http/server.go`

`NewServer` принимает `handler.ProductStore`:
```go
func NewServer(addr string, store handler.ProductStore) *Server
```

### 5. Обновить `main.go`
**Файл**: `cmd/choice/main.go`

Создать `repository.NewProductRepository(pool)` и передать в `httpserver.NewServer(cfg.Server.Addr, repo)`.

### 6. Обновить `swagger.yaml`
**Файл**: `swagger.yaml`

Добавить схему `Product` и пять эндпоинтов (`POST /products`, `GET /products`, `GET /products/{id}`, `PUT /products/{id}`, `DELETE /products/{id}`).

### 7. Создать файл с curl-примерами
**Файл**: `docs/examples/products.sh`

Формат: bash-скрипт с curl-командами для каждого эндпоинта (Create, List, GetByID, Update, Delete). Стандартное расположение — `docs/examples/`.

### 8. Тесты на хендлер
**Файл**: `internal/http/handler/product_test.go`

- Mock-реализация `ProductStore` (вручную, без сторонних mock-библиотек)
- Тест каждого хендлера: happy path + error cases (404, 400, 405)
- Использовать `httptest.NewRequest` / `httptest.NewRecorder`

### 9. Тесты на репозиторий (интеграционные)
**Файл**: `internal/repository/product_repository_test.go`

- Build tag `//go:build integration`
- Используют реальный `pgxpool.Pool` (DSN из env `TEST_DATABASE_DSN`)
- Тестируют Create → GetByID → Update → Delete → List
- `t.Cleanup` для отката данных

### 10. Тесты на db connector
**Файл**: `internal/db/db_test.go`

- Build tag `//go:build integration`
- `TestConnect_Success` — успешное подключение по валидному DSN
- `TestConnect_InvalidDSN` — возврат ошибки при невалидном DSN
- `TestConnect_Unreachable` — возврат ошибки при недоступном хосте

---

## Порядок выполнения

```
1  internal/http/handler/helpers.go     (writeJSON, respondError)
2  internal/http/handler/product.go     (ProductStore, ProductHandler + методы)
3  internal/http/router.go              (принять store, зарегистрировать маршруты)
4  internal/http/server.go              (принять store)
5  cmd/choice/main.go                   (wire-up репозитория)
6  swagger.yaml                         (добавить схему и эндпоинты)
7  docs/examples/products.sh            (curl-примеры)
8  internal/http/handler/product_test.go
9  internal/repository/product_repository_test.go
10 internal/db/db_test.go
```
