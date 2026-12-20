# ВышМаркет

Два микросервиса маркетплейса и API Gateway. Пользователь создаёт счёт, пополняет его и оформляет заказы. Заказ оплачивается асинхронно через Kafka. Деньги за заказ списываются не больше одного раза, даже если сообщение пришло повторно.


## Запуск

```bash
docker compose up --build
```

API: http://localhost:8080, Swagger UI: http://localhost:8080/swagger/. Остановить и удалить данные: `docker compose down -v`.

```bash
curl -s -X POST localhost:8080/user/u1/account
curl -s -X POST localhost:8080/user/u1/account/add -d '{"amount": "150.00"}'
curl -s -X POST localhost:8080/user/u1/orders -d '{"amount": "100.00", "description": "Кружка"}'  # NEW
sleep 2
curl -s localhost:8080/user/u1/orders/1   # FINISHED
curl -s localhost:8080/user/u1/account    # 50.00
```

## Архитектура

```mermaid
flowchart LR
    Client([Клиент]) -->|HTTP| GW[API Gateway :8080]
    GW -->|/user/.../orders| OR[Orders]
    GW -->|/user/.../account| PA[Payments]
    OR -->|payment-requests| K[[Kafka]]
    K -->|payment-requests| PA
    PA -->|payment-results| K
    K -->|payment-results| OR
    OR --- ORDB[(orders: orders, outbox)]
    PA --- PADB[(payments: accounts, inbox, outbox)]
```

- **Gateway** только проксирует запросы по пути и отдаёт Swagger.
- **Orders и Payments** не вызывают друг друга по HTTP, общаются только через Kafka. Наружу открыт только порт Gateway.
- **Стек:** Go 1.27, `net/http`, `segmentio/kafka-go`, `pgx`, `shopspring/decimal`, Kafka в режиме KRaft.

## API

`user_id` передаётся в пути. Суммы передаются строками (`"100.50"`): больше 0, не больше двух знаков после запятой. Ошибка: `{"error": "текст"}`.

| Метод | Путь | Тело | Ответ |
|---|---|---|---|
| `POST` | `/user/{user_id}/account` | — | `201`; `409`, если счёт уже есть |
| `GET` | `/user/{user_id}/account` | — | `200` баланс; `404` |
| `POST` | `/user/{user_id}/account/add` | `{"amount": "100.50"}` | `200` новый баланс; `400`; `404` |
| `POST` | `/user/{user_id}/orders` | `{"amount": "99.90", "description": "..."}` | `201` заказ `NEW`; `400` |
| `GET` | `/user/{user_id}/orders` | — | `200` заказы по возрастанию `id` |
| `GET` | `/user/{user_id}/orders/{id}` | — | `200`; `400`; `404`, если заказа нет или он чужой |

Статусы заказа: `NEW` → `FINISHED` (оплачен) или `CANCELLED` (нет счёта или не хватает денег).

## Сценарий оплаты

```mermaid
sequenceDiagram
    participant C as Клиент
    participant O as Orders
    participant K as Kafka
    participant P as Payments

    C->>O: POST /user/{user_id}/orders
    O->>O: TX: заказ NEW + outbox
    O-->>C: 201 {status: NEW}
    O->>K: relay → payment-requests
    K->>P: задача на оплату
    P->>P: inbox (ON CONFLICT DO NOTHING), commit offset
    P->>P: TX: CAS-списание + outbox + inbox processed
    P->>K: relay → payment-results
    K->>O: результат
    O->>O: UPDATE status WHERE status = 'NEW', commit offset
```

## Паттерны отказоустойчивости  
- **Transactional Outbox (Orders и Payments)**  
Сообщение пишется в `outbox` в той же транзакции, что и данные: заказ не создастся без задачи на оплату, а списание без результата. Relay раз в секунду отправляет до 100 записей и ставит `sent_at` только после подтверждения брокера (`acks=all`). Если Kafka недоступна, записи ждут.

- **Transactional Inbox (Payments)**  
Задача сохраняется в `inbox` с первичным ключом `order_id`, дубль не вставляется. Обработка выделена в отдельный шаг: списание, запись результата в `outbox` и пометка «обработано» идут одной транзакцией.

- **At-least-once**  
Offset коммитится только после коммита в БД. При сбое Kafka доставит сообщение снова, при ошибке обработки consumer повторяет то же сообщение.

- **Effectively exactly once**  
В Payments ключом идемпотентности служит `order_id` в inbox. В Orders статус меняется только из `NEW`, поэтому повторный результат ничего не меняет.

- **Условный CAS для баланса**  
`UPDATE accounts SET balance = balance - x WHERE user_id = ... AND balance >= x`. Если строка затронута, результат `SUCCESS`, иначе `FAIL`. Пополнение: `balance = balance + x`. Параллельные операции не теряются, баланс не уходит в минус (дополнительно `CHECK (balance >= 0)`).

## Структура проекта

У каждого сервиса свой `go.mod` и `Dockerfile`. Слои: `handler` → `service` → `repository`, плюс `model` и `broker`.

```
docker-compose.yml
gateway/
  main.go
  api/openapi.yaml               — описание API для Swagger
  internal/handler/handler.go    — проксирование и Swagger UI
payments/
  main.go                        — сборка зависимостей, запуск горутин
  internal/broker/kafka.go       — publisher и consumer Kafka
  internal/handler/handler.go    — HTTP: счета
  internal/model/                — account.go, messages.go, money.go
  internal/repository/
    schema.sql                   — accounts, inbox, outbox
    accounts.go                  — создание, баланс, пополнение
    inbox.go                     — inbox и оплата одной транзакцией (CAS)
    outbox.go, repository.go
  internal/service/
    accounts.go                  — счета
    payments.go                  — inbox: приём и обработка
    relay.go                     — outbox relay
orders/
  main.go                        — как в payments
  internal/broker/kafka.go       ≈ копия payments
  internal/handler/handler.go    — HTTP: заказы
  internal/model/
    order.go, messages.go
    money.go                     ≈ копия payments
  internal/repository/
    schema.sql                   — orders, outbox
    orders.go                    — заказ + outbox одной транзакцией, обновление статуса
    outbox.go                    ≈ копия payments
    repository.go                ≈ копия payments
  internal/service/
    orders.go                    — заказы
    results.go                   — приём результатов оплаты
    relay.go                     ≈ копия payments
```

`≈ копия payments` означает, что файл отличается только путём импорта модуля и комментарием. Каждый сервис собран отдельным модулем, поэтому общий код скопирован, а не вынесен в библиотеку. `Dockerfile` тоже совпадает с точностью до имени сервиса.

## Роль ИИ

Все решения принимал я: стек, API, механизм баланса, ключ идемпотентности, параметры relay, что упростить и от чего отказаться. ИИ помогал написать код с комментариями и этот README.
