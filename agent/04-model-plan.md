# План реализации: модель Product и CRUD-операции

## Анализ исходной Java-модели

| Java-тип         | Go-тип       | Поле Go      | Тег DB          | Комментарий                              |
|------------------|--------------|--------------|-----------------|------------------------------------------|
| `Integer id`     | `int64`      | `ID`         | `db:"id"`       | int64 — идиоматичен в Go для PK          |
| `String code`    | `string`     | `Code`       | `db:"code"`     |                                          |
| `String name`    | `string`     | `Name`       | `db:"name"`     |                                          |
| `Float rate`     | `float64`    | `Rate`       | `db:"rate"`     | float64 предпочтительнее float32         |
| `Comment comment`| `*string`    | `Comment`    | `db:"comment"`  | nullable — используем указатель          |
| `Integer lastSyncAt` | `*int64` | `LastSyncAt` | `db:"last_sync_at"` | nullable unix-timestamp               |
| `boolean isModerated` | `bool` | `IsModerated`| `db:"is_moderated"` |                                     |

## Шаги реализации

### Шаг 1 — Модель (`internal/model/product.go`)
- Создать пакет `model`
- Объявить структуру `Product` с полями, тегами `db:` и Go-документацией

### Шаг 2 — SQL-схема (`migrations/` или `schema.sql`)
```sql
CREATE TABLE products (
    id           SERIAL PRIMARY KEY,
    code         TEXT        NOT NULL,
    name         TEXT        NOT NULL,
    rate         DOUBLE PRECISION NOT NULL,
    comment      TEXT,
    last_sync_at BIGINT,
    is_moderated BOOLEAN     NOT NULL DEFAULT FALSE
);
```

### Шаг 3 — Репозиторий (`internal/repository/product_repository.go`)
- Создать структуру `ProductRepository` с зависимостью `*pgxpool.Pool`
- Реализовать методы:
  - `Create(ctx, Product) (*Product, error)` — INSERT … RETURNING
  - `GetByID(ctx, id int64) (*Product, error)` — SELECT WHERE id = $1
  - `List(ctx) ([]Product, error)` — SELECT ORDER BY id
  - `Update(ctx, Product) (*Product, error)` — UPDATE … WHERE id RETURNING
  - `Delete(ctx, id int64) error` — DELETE WHERE id, проверка RowsAffected
- Вынести вспомогательный `scanProduct(scanner)` для повторного использования

### Шаг 4 — Тесты (`internal/repository/product_repository_test.go`)
- Использовать testcontainers-go или тестовую БД
- Покрыть каждый CRUD-метод
- Проверить граничные случаи: `GetByID` несуществующей записи → `pgx.ErrNoRows`

## Результат

| Артефакт                                         | Статус  |
|--------------------------------------------------|---------|
| `internal/model/product.go`                      | ✅ готов |
| `internal/repository/product_repository.go`      | ✅ готов |
| `internal/repository/product_repository_test.go` | ⬜ TODO  |
| SQL-миграция                                     | ⬜ TODO  |
