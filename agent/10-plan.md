# План реализации: интеграция proto в handler Create

## Анализ текущего состояния

| Артефакт | Состояние |
|---|---|
| `proto/product.proto` | Определены `Product` и `Comment`. `ProductCreateRequest` **отсутствует** |
| `internal/proto/productpb/product.pb.go` | Содержит `Product`, `Comment` и `ProductCreateRequest` — файл **опережает** `.proto` |
| `internal/http/handler/product.go` | Метод `Create` **уже** декодирует `productpb.ProductCreateRequest` |
| `internal/http/handler/product_test.go` | Тесты отправляют JSON напрямую; поля соответствуют `ProductCreateRequest` |
| `swagger.yaml` | Схема `ProductRequest` использует `last_sync_at: int64`, поле `comment` отсутствует |

**Ключевое несоответствие**: источником правды должен быть `.proto`, но `ProductCreateRequest` в нём не описан — нужно синхронизировать.

---

## Шаги реализации

### Шаг 1 — Обновить `proto/product.proto`

Добавить сообщение `ProductCreateRequest` после `Product`:

```proto
message ProductCreateRequest {
  string code = 1;
  string name  = 2;
  float  rate  = 3;
  optional int32 last_sync_at  = 4;
  bool   is_moderated          = 5;
}
```

Поля `id` и `comment` намеренно отсутствуют: `id` генерирует БД, `comment` создаётся отдельным ресурсом.

---

### Шаг 2 — Регенерировать `product.pb.go`

Выполнить из корня проекта:

```bash
protoc \
  --go_out=. \
  --go_opt=paths=source_relative \
  --go_opt=Mproto/product.proto=choice/internal/proto/productpb \
  proto/product.proto
```

Переместить результат в `internal/proto/productpb/product.pb.go`.  
Убедиться, что структура `ProductCreateRequest` и её getter-методы соответствуют ожидаемым в хендлере.

---

### Шаг 3 — Проверить и скорректировать хендлер

Файл: `internal/http/handler/product.go`, метод `Create`.

Текущий маппинг корректен, но нужно убедиться:

- `req.LastSyncAt` — тип `*int32` (optional в proto); логика конвертации в `*time.Time` через `time.Unix(int64(*req.LastSyncAt), 0)` сохраняется.
- Поле `Comment` в `model.Product` — **не** заполняется из Create-запроса (правильно: comment — отдельный ресурс).
- Удалить неиспользуемую структуру `productRequest.Comment *string` если она больше нигде не нужна (используется только в `Update` — оставить).

Изменений в самом методе `Create` не требуется — он уже использует `productpb.ProductCreateRequest`.

---

### Шаг 4 — Обновить тесты

Файл: `internal/http/handler/product_test.go`.

Тесты `TestProductHandler_Create_*` отправляют raw JSON. Это допустимо, так как `json.Decoder` работает с proto-структурой через JSON-теги.

Что нужно проверить / скорректировать:

1. **`TestProductHandler_Create_OK`** — тело запроса уже содержит `"comment": "this must be ignored"`. Убедиться, что комментарий к тесту точно описывает, почему поле игнорируется (поле отсутствует в `ProductCreateRequest`).
2. **`TestProductHandler_Create_InvalidBody`** — без изменений.
3. **`TestProductHandler_Create_StoreError`** — без изменений.
4. Добавить тест **`TestProductHandler_Create_NoLastSyncAt`** — запрос без поля `last_sync_at`; ожидается, что `p.LastSyncAt == nil` в вызове store.

---

### Шаг 5 — Пример curl-запроса

```bash
# Создать продукт (все поля)
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
    "code": "PROD-001",
    "name": "Основной продукт",
    "rate": 4.5,
    "last_sync_at": 1700000000,
    "is_moderated": false
  }'

# Создать продукт (без last_sync_at — опциональное поле)
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
    "code": "PROD-002",
    "name": "Новый продукт",
    "rate": 3.0,
    "is_moderated": true
  }'
```

Поле `comment` в запросе **игнорируется** — оно не является частью `ProductCreateRequest`.

---

### Шаг 6 — Обновить `swagger.yaml`

Изменить схему `ProductRequest` в разделе `components/schemas`:

| Поле | До | После |
|---|---|---|
| `last_sync_at.format` | `int64` | `int32` (unix timestamp, соответствует proto) |
| Наличие `comment` | отсутствует | должно **отсутствовать** (уже корректно) |

Обновить `example` в секции `POST /products`:

```yaml
example:
  code: "PROD-001"
  name: "Основной продукт"
  rate: 4.5
  last_sync_at: 1700000000
  is_moderated: false
```

Добавить описание к полю `last_sync_at` в схеме:

```yaml
last_sync_at:
  type: integer
  format: int32
  nullable: true
  description: Unix timestamp последней синхронизации
  example: 1700000000
```

---

## Порядок выполнения

```
Шаг 1 → Шаг 2 → Шаг 3 → Шаг 4 → Шаг 5 → Шаг 6
```

Шаги 5 и 6 независимы друг от друга, можно выполнять параллельно.

## Затронутые файлы

| Файл | Действие |
|---|---|
| `proto/product.proto` | добавить `ProductCreateRequest` |
| `internal/proto/productpb/product.pb.go` | регенерировать |
| `internal/http/handler/product.go` | проверить, минимальные правки если нужно |
| `internal/http/handler/product_test.go` | добавить тест `TestProductHandler_Create_NoLastSyncAt` |
| `swagger.yaml` | обновить схему `ProductRequest` и example |
