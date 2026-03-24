#!/usr/bin/env bash
# Примеры curl-запросов для API продуктов.
# Базовый URL задаётся переменной BASE_URL (по умолчанию http://localhost:8080).

BASE_URL="${BASE_URL:-http://localhost:8080}"

echo "=== Создать продукт (POST /products) ==="
curl -s -X POST "$BASE_URL/products" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "PROD-001",
    "name": "Основной продукт",
    "rate": 4.5,
    "comment": "Тестовый комментарий",
    "is_moderated": false
  }' | jq .

echo ""
echo "=== Список продуктов (GET /products) ==="
curl -s "$BASE_URL/products" | jq .

echo ""
echo "=== Получить продукт по ID (GET /products/1) ==="
curl -s "$BASE_URL/products/1" | jq .

echo ""
echo "=== Обновить продукт (PUT /products/1) ==="
curl -s -X PUT "$BASE_URL/products/1" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "PROD-001-UPD",
    "name": "Обновлённый продукт",
    "rate": 4.8,
    "comment": "Обновлённый комментарий",
    "is_moderated": true
  }' | jq .

echo ""
echo "=== Удалить продукт (DELETE /products/1) ==="
curl -s -o /dev/null -w "HTTP status: %{http_code}\n" -X DELETE "$BASE_URL/products/1"

echo ""
echo "=== Ошибка: несуществующий продукт (GET /products/9999) ==="
curl -s "$BASE_URL/products/9999" | jq .

echo ""
echo "=== Ошибка: некорректный ID (GET /products/abc) ==="
curl -s "$BASE_URL/products/abc" | jq .
