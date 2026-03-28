[![Go Version](https://img.shields.io/github/go-mod/go-version/mikhailshtv/notification-service)](https://github.com/mikhailshtv/notification-service)
[![Go Report Card](https://goreportcard.com/badge/github.com/mikhailshtv/notification-service)](https://goreportcard.com/report/github.com/mikhailshtv/notification-service)
[![CI Pipeline](https://github.com/mikhailshtv/notification-service/actions/workflows/notification-service-ci.yml/badge.svg)](https://github.com/mikhailshtv/notification-service/actions/workflows/notification-service-ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

# notification-service

**notification-service** — микросервис email-уведомлений для [stockLkBack](https://github.com/mikhailshtv/stockLkBack). Подписывается на топик Kafka и отправляет письма пользователям при создании, изменении или смене статуса заказа.

## Как это работает

```
stockLkBack → Kafka (order-events) → notification-service → SMTP → пользователь
```

Сервис потребляет события трёх типов:

| Событие | Когда отправляется |
|---|---|
| `ORDER_CREATED` | Заказ успешно создан |
| `ORDER_UPDATED` | Состав или стоимость заказа изменены |
| `ORDER_STATUS_CHANGED` | Статус заказа обновлён |

## Запуск

Скопируй `.env.example` в `.env` и заполни SMTP-credentials:

```sh
cp .env.example .env
```

```sh
docker-compose up --build
```

> Перед запуском должна быть поднята сеть `stocklk-network` (создаётся при старте stockLkBack).

Локально:

```sh
go run ./cmd/main.go -c config/config.yaml
```

## Конфигурация

`config/config.yaml`:

```yaml
kafka:
  brokers:
    - kafka:9092
  topic: order-events
  group_id: notification-service

smtp:
  host: sandbox.smtp.mailtrap.io
  port: "587"
  user_env_key: SMTP_USER
  from_env_key: SMTP_FROM
  pass_env_key: SMTP_PASS

logging:
  level: info
```

Credentials передаются через переменные окружения в файле `.env` (см. `.env.example`). Если `SMTP_USER` не задан, используется значение `SMTP_FROM` (подходит для Gmail).

## Тесты

```sh
go test -race -count 100 ./...
```

## Линтер

```sh
golangci-lint run -v --out-format=colored-line-number --timeout=5m
```
