# План реализации фронтенда (веб-админка)

## Структура файлов

```
front/
  index.html           — Список продуктов
  product-create.html  — Форма создания продукта
  product-edit.html    — Форма редактирования продукта (фото + комментарий)
  js/
    config.js          — Константы API_BASE и USER_ID
    products-list.js   — Логика страницы списка
    product-create.js  — Логика страницы создания
    product-edit.js    — Логика страницы редактирования
```

## Шаги реализации

### 1. Инфраструктура Go-сервера (`internal/http/router.go`)
- Добавить `withCORS` middleware (заголовки CORS + обработка OPTIONS preflight)
- Добавить `http.FileServer` для раздачи `front/` по корневому пути `/`
- Вернуть `withCORS(mux)` вместо голого `mux`

### 2. `front/js/config.js`
- Константа `API_BASE = 'http://localhost:8080'`
- Константа `USER_ID = 4`

### 3. `front/index.html` + `front/js/products-list.js`
- Загрузить список: `GET /products`
- Отрисовать Bootstrap-таблицу: ID, Код, Название, Рейтинг, Проверен, Действия
- Кнопка «Редактировать» → `product-edit.html?id={ID}`
- Кнопка «Удалить» → `DELETE /products/{id}` с подтверждением, затем обновить список
- Кнопка «+ Добавить продукт» → `product-create.html`

### 4. `front/product-create.html` + `front/js/product-create.js`
- Bootstrap-форма: code (text, required), name (text, required), rate (number, required), comment (textarea), last_sync_at (number), is_moderated (checkbox)
- Submit → `POST /products` с JSON-телом
- Успех → редирект на `index.html`

### 5. `front/product-edit.html` + `front/js/product-edit.js`
- **Секция продукта**: id из `?id=X` в URL → `GET /products/{id}` → заполнить форму → `PUT /products/{id}`
- **Секция фотографий**:
  - `GET /products/{id}/photos` → список превью с кнопкой «Удалить»
  - Форма загрузки нового фото: `POST /photos` (multipart/form-data: product_id, user_id, is_main, file)
  - `DELETE /photos/{id}`
- **Секция комментария**:
  - `GET /products/{id}/comments` → найти комментарий с `UserID === USER_ID`
  - Если найден: заполнить форму, submit → `PUT /comments/{id}`
  - Если не найден: пустая форма, submit → `POST /comments`

## Формат JSON-ответов (ключи PascalCase, т.к. модели без json-тегов)

| Модель    | Ключи ответа                                              |
|-----------|-----------------------------------------------------------|
| Product   | `ID`, `Code`, `Name`, `Rate`, `Comment`, `LastSyncAt`, `IsModerated` |
| Comment   | `ID`, `UserID`, `ProductID`, `Comment`                   |
| Photo     | `ID`, `ProductID`, `UserID`, `FileName`, `FileData` (base64), `IsMain` |

Тела запросов (POST/PUT) используют snake_case согласно json-тегам request-структур.

## Ключевые решения

- **Минимум JS**: HTML5 для структуры и нативной валидации, JS только для API-вызовов и динамического рендеринга
- **JS отдельно от HTML**: весь JS в `front/js/*.js`, подключается через `<script src="...">` в конце `<body>`
- **USER_ID = 4**: единственное определение в `config.js`
- **Без пагинации**: весь список за один запрос
- **Валидация**: HTML5 атрибуты `required`, `type="number"`, `step`, `accept`
- **Фото как base64**: `<img src="data:image/*;base64,{FileData}" />`
