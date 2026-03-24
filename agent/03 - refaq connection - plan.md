# План: рефакторинг подключения к БД через конфиг-файл

## Цель
Заменить `.env`-переменные окружения на YAML-конфиг файл. Приложение читает конфиг при старте, строит DSN самостоятельно.

---

## Шаги реализации

### 1. Добавить зависимость `gopkg.in/yaml.v3`
- `go get gopkg.in/yaml.v3`
- Обновится `go.mod` / `go.sum`.

### 2. Создать модель и загрузчик конфига — `internal/config/config.go`
- Структура `Config` с вложенными `ServerConfig` и `DatabaseConfig`.
- Метод `(d DatabaseConfig) DSN() string` — собирает строку подключения.
- Функция `Load(path string) (*Config, error)` — читает YAML-файл, десериализует, валидирует обязательные поля.

```
internal/config/
  config.go
```

### 3. Создать `config/config.yaml`
- Содержит настройки сервера (`addr`) и базы данных (`host`, `port`, `user`, `password`, `name`, `ssl_mode`).
- Значения соответствуют тому, что использует `docker-compose.yml` по умолчанию.

```
config/
  config.yaml
```

### 4. Обновить `cmd/choice/main.go`
- Убрать чтение `DATABASE_URL` из окружения.
- Принять путь к конфигу через флаг `-config` (дефолт: `config/config.yaml`).
- Вызвать `config.Load(...)` при старте.
- Передать `cfg.Database.DSN()` в `db.Connect(...)`.
- Передать `cfg.Server.Addr` в `httpserver.NewServer(...)`.

### 5. Обновить `docker-compose.yml`
- Заменить переменные `${VAR}` на хардкод-значения, совпадающие с `config.yaml`.
- `.env` больше не нужен для docker-compose.

### 6. Удалить `.env` и `.env.example`
- Файлы становятся ненужными.

---

## Структура после рефакторинга

```
choice/
├── cmd/choice/main.go         # читает флаг -config, загружает конфиг
├── config/
│   └── config.yaml            # конфиг приложения
├── internal/
│   ├── config/
│   │   └── config.go          # Config, ServerConfig, DatabaseConfig, Load()
│   ├── db/db.go               # без изменений
│   └── ...
├── docker-compose.yml         # без ссылок на .env
└── Makefile
```
