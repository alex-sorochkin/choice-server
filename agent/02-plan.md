## План реализации: добавление базы данных PostgreSQL

### 1. Создание `docker-compose.yml`
- Добавить файл `docker-compose.yml` в корень проекта.
- Описать сервис `postgres`:
  - Образ: `postgres:17-alpine` (минимальный, стабильный).
  - Задать переменные окружения: `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`.
  - Пробросить порт `5432:5432`.
  - Подключить именованный volume `postgres_data` для сохранения данных между перезапусками.
  - Добавить `healthcheck` (через `pg_isready`), чтобы зависимые сервисы ждали готовности БД.

### 2. Файл `.env` / `.env.example`
- Создать `.env.example` с дефолтными значениями переменных окружения для docker-compose:
  ```
  POSTGRES_USER=choice
  POSTGRES_PASSWORD=secret
  POSTGRES_DB=choice_db
  POSTGRES_PORT=5432
  ```
- Добавить `.env` в `.gitignore` (не коммитить реальные секреты).
- `docker-compose.yml` читает переменные через `${VAR}` из `.env`.

### 3. Обновление `Makefile`
- Добавить цели:
  - `db-up` — запустить контейнер с postgres (`docker compose up -d postgres`).
  - `db-down` — остановить контейнер (`docker compose down`).
  - `db-logs` — смотреть логи БД (`docker compose logs -f postgres`).

### 4. Проверка работоспособности
- Поднять БД: `make db-up`.
- Проверить готовность через `docker compose ps` — сервис должен быть `healthy`.
- Подключиться: `psql -h localhost -U choice -d choice_db`.
