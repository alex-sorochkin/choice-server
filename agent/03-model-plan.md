## План реализации: модель Product и CRUD-операции

### 1. Зависимости
- Добавить `github.com/jackc/pgx/v5` — нативный PostgreSQL-драйвер для Go (без `database/sql`).
- Установить через `go get github.com/jackc/pgx/v5`.

### 2. Трансформация Java-модели в Go

| Java                     | Go                    | Причина                              |
|--------------------------|-----------------------|--------------------------------------|
| `Integer id`             | `int64`               | Стандартный тип для PK               |
| `String code`            | `string`              | Прямое соответствие                  |
| `String name`            | `string`              | Прямое соответствие                  |
| `Float rate`             | `float64`             | Предпочтительная точность в Go       |
| `Comment comment`        | `*string`             | Nullable текстовое поле              |
| `Integer lastSyncAt`     | `*int64`              | Nullable Unix timestamp              |
| `boolean isModerated`    | `bool`                | Прямое соответствие                  |

Файл: `internal/model/product.go`

### 3. Подключение к БД
- Файл: `internal/db/db.go`
- Читает DSN из переменной окружения `DATABASE_URL`.
- Функция `Connect(ctx, dsn) (*pgxpool.Pool, error)` возвращает пул соединений.
- Закрытие пула через `pool.Close()` вызывается в `main.go` через `defer`.

### 4. SQL-миграция
- Файл: `migrations/001_create_products.sql`
- Создаёт таблицу `products` с колонками, соответствующими модели.
- Индекс по `code` (уникальный).

### 5. Репозиторий с CRUD
- Файл: `internal/repository/product_repository.go`
- Структура `ProductRepository` с полем `pool *pgxpool.Pool`.
- Конструктор `NewProductRepository(pool) *ProductRepository`.
- Методы:
  - `Create(ctx, product) (*model.Product, error)`
  - `GetByID(ctx, id) (*model.Product, error)`
  - `List(ctx) ([]model.Product, error)`
  - `Update(ctx, product) (*model.Product, error)`
  - `Delete(ctx, id) error`

### 6. Обновление `main.go`
- Читать `DATABASE_URL` из переменных окружения.
- Инициализировать пул соединений через `db.Connect(ctx, dsn)`.
- Передавать пул в репозиторий (подготовка к DI).
- Закрывать пул при завершении через `defer pool.Close()`.

### 7. Обновление `.env.example`
- Добавить переменную `DATABASE_URL=postgres://choice:secret@localhost:5432/choice_db`.
