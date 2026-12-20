# Web Push-уведомления

Спецификация in-process browser push через Web Push Protocol (VAPID).
Схема БД: [database.dbml](./database.dbml).

## Назначение

Доставлять push-уведомления в браузер по событию `ServiceAlert` (после политики mute/порога).
Доставка выполняется **внутри** `devband-api-gateway` через in-process `pkg/eventbus`.

## Модель данных

Одна сущность:

1. **`push_subscriptions`** — подписки браузера (`endpoint` unique; ключи `p256dh` / `auth`).

Подробности полей и индексов — в [database.dbml](./database.dbml).

## Runtime-поток

```mermaid
sequenceDiagram
    participant Poller
    participant Bus as eventbus
    participant Alerting
    participant Push as PushNotifier
    participant DB as PostgreSQL
    participant Provider as Push Service

    Poller->>Bus: ServiceStateUpdated
    Bus->>Alerting: evaluate policy
    Alerting->>Bus: ServiceAlert
    Bus->>Push: NotifyAlert(event)

    Push->>Push: VAPID keys configured?
    alt нет ключей
        Push-->>Bus: skip
    else keys ok
        Push->>DB: list subscriptions
        Push->>Push: marshal JSON payload
        loop каждая подписка
            Push->>Provider: SendNotification(endpoint, payload)
        end
    end
```

Кратко:

1. Alerting публикует `ServiceAlert` (инцидент или recovery).
2. `PushNotifier` получает только это событие — сырой `ServiceStatusChanged` игнорируется.
3. При наличии VAPID-ключей — JSON payload → рассылка по всем подпискам.

## Payload

Фиксированный JSON на основе `ServiceAlert`:

| Поле | Тип | Описание |
|------|-----|----------|
| `event_id` | string (UUID) | ID события |
| `service_id` | string (UUID) | ID сервиса |
| `service_name` | string | Имя сервиса |
| `status` | `healthy\|degraded\|down\|unknown` | Новый статус |
| `previous_status` | то же | Предыдущий статус |
| `severity` | string | Уровень |
| `failed_probes` | string[] | Неуспешные пробы |
| `active_probe` | string | Активная проба |
| `checked_at` | string (RFC3339) | Момент проверки |

## REST API

Префикс `/push`.

| Метод | Путь | Описание |
|-------|------|----------|
| `GET` | `/push/vapid-public-key` | Публичный VAPID-ключ для подписки клиента |
| `POST` | `/push/subscriptions` | Создать/обновить подписку (`endpoint`, `keys.p256dh`, `keys.auth`) |
| `DELETE` | `/push/subscriptions` | Удалить подписку по `endpoint` |

## Конфигурация

| Переменная | Описание |
|------------|----------|
| `VAPID_PUBLIC_KEY` | Публичный VAPID-ключ |
| `VAPID_PRIVATE_KEY` | Приватный VAPID-ключ |
| `VAPID_SUBJECT` | Subject для VAPID (email или `mailto:`) |

Генерация ключей:

```bash
npx web-push generate-vapid-keys --json
```

Без настроенных ключей отправка пропускается (debug-лог), API подписки остаётся доступным.

## Notify (optional replacement path)

In-process VAPID delivery is unchanged. When `NOTIFY_GRPC_ADDR`, `NOTIFY_API_KEY`, and `NOTIFY_AMQP_URL` are set, the gateway also:

1. Dual-writes `Subscribe` / `Unsubscribe` to notify over gRPC (`x-api-key`).
2. Stores `push_subscriptions.notify_subscription_id` returned by notify.
3. Fans out `PushNotifier` delivery to both the local webpush sender and notify's RabbitMQ `notify.push.send` queue.

REST `/push` stays the same. If notify is down at startup, the gateway logs the error and keeps the in-process path.

During migration, use the same VAPID key pair on notify and this service (or accept that new subscriptions use notify's public key when it is reachable).

## Безопасность

- Приватный VAPID-ключ только в env/config, не отдавать клиенту.
- Публичный ключ доступен через `GET /push/vapid-public-key`.
- Ключи подписки (`p256dh`, `auth`) хранятся в БД; не логировать целиком в plaintext.
- Ответ провайдера `403` трактуется как мёртвая подписка (клиент должен переподписаться).
