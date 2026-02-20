# Subscription API

REST API сервис для управления подписками пользователей и подсчета расходов. Написан на Go (Gin, PostgreSQL) с применением Clean Architecture. При запуске автоматически накатываются миграции БД.

## Запуск приложения

Для запуска сервиса и базы данных выполните команду в корне проекта:

```bash
docker-compose up --build -d
```

Документация Swagger доступна по адресу: http://localhost:8080/swagger/index.html

## Примеры запросов

### Создание подписки
```http
POST http://localhost:8080/api/v1/subscriptions/
Content-Type: application/json

{
    "user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
    "service_name": "Netflix",
    "price": 5000,
    "start_date": "2024-01-01T00:00:00Z",
    "end_date": "2024-12-31T00:00:00Z"
}
```

### Получение суммы трат
Возвращает сумму за указанный период. Параметры service_name, start_date и end_date являются необязательными.
```http
GET http://localhost:8080/api/v1/subscriptions/total?user_id=a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11&service_name=Netflix&start_date=2024-01-01T00:00:00Z
```

### Обновление подписки
```http
PUT http://localhost:8080/api/v1/subscriptions/7a1b2c3d-4e5f-6g7h-8i9j-0k1l2m3n4o5p
Content-Type: application/json

{
    "service_name": "Spotify Premium",
    "price": 2500,
    "start_date": "2024-02-01T00:00:00Z",
    "end_date": "2025-02-01T00:00:00Z"
}
```

### Удаление подписки
```http
DELETE http://localhost:8080/api/v1/subscriptions/7a1b2c3d-4e5f-6g7h-8i9j-0k1l2m3n4o5p
```