# Polling / мониторинг

Спецификация health-check мониторимых сервисов.
Схема БД: [database.dbml](./database.dbml).

## Назначение

Хранить конфигурацию проверяемых сервисов, периодически выполнять HTTP-пробы
по комбинациям `(host × endpoint)`, агрегировать статус и публиковать
`StatusChangedEvent` при смене состояния.

## Модель данных

| Сущность | Назначение |
|----------|------------|
| `services` | Мониторимый сервис (таймаут, интервал поллинга) |
| `hosts` | Fallback-хосты сервиса (`value`, `sort_order`) |
| `endpoints` | HTTP-пути проверки (`path`) |
| `service_states` | Агрегированное состояние сервиса |
| `check_results` | Результаты отдельных проб |

Hosts и endpoints **не связаны** друг с другом — оба принадлежат сервису независимо.
Подробности полей, enum и индексов — в [database.dbml](./database.dbml).

## Алгоритм поллинга

1. Сформировать список хостов по `sort_order` (меньше = раньше).
2. Сформировать список эндпоинтов.
3. Для каждой пары `(host, endpoint)` выполнить `GET {host.value}{endpoint.path}`.
4. Агрегировать результат:

| Статус | Условие |
|--------|---------|
| `DOWN` | Все пробы недоступны |
| `DEGRADED` | Успешна хотя бы одна, но не все |
| `HEALTHY` | Все пробы успешны |
| `UNKNOWN` | Проверка ещё не выполнялась |

Пример порядка для одного endpoint и трёх hosts:

1. `https://api.example.com/api/v4/ping`
2. `https://standby.example.com/api/v4/ping`
3. `http://192.168.1.10:8080/api/v4/ping`

## Runtime-поток

```mermaid
sequenceDiagram
    participant Tick as Poll tick
    participant Poller
    participant Prober as HTTP Prober
    participant DB as PostgreSQL
    participant Pub as StatusPublisher

    Tick->>Poller: Run cycle
    Poller->>DB: load enabled services / hosts / endpoints
    loop каждая пара host × endpoint
        Poller->>Prober: GET host+path
        Prober-->>Poller: ProbeResponse
    end
    Poller->>DB: upsert service_states, insert check_results
    alt статус изменился
        Poller->>Pub: PublishStatusChanged(event)
    end
```

## GraphQL API

CRUD конфигурации и чтение состояния:

**Queries:** `services`, `service`, `service_by_name`, `service_state`, `latest_check_results`, `services_availability`

Хосты и эндпоинты доступны только как поля `Service` (`hosts`, `endpoints`). Отдельных query/mutation для них нет.

**Mutations:** `create_service`, `update_service`, `delete_service`

Пример:

```graphql
mutation {
  create_service(input: {
    name: "payments-api"
    description: "Payments API"
    ping_timeout_ms: 5000
    poll_interval_sec: 30
    hosts: [{ value: "https://example.com" }]
    endpoints: [{ name: "health", path: "/health" }]
  }) {
    service { id name hosts { id value } endpoints { id name path } }
    errors { message code }
  }
}
```

## Событие StatusChangedEvent

Публикуется при смене агрегированного статуса (in-process eventbus):

| Поле | Тип | Описание |
|------|-----|----------|
| `event_id` | UUID | ID события |
| `service_id` | UUID | ID сервиса |
| `service_name` | string | Имя сервиса |
| `status` | enum | Новый статус |
| `previous_status` | enum | Предыдущий статус |
| `severity` | string | Уровень (напр. `warn`) |
| `failed_probes` | string[] | Неуспешные URL |
| `active_probe` | string | Успешная проба |
| `checked_at` | timestamptz | Момент проверки |

## Конфигурация

| Переменная | По умолчанию | Описание |
|------------|--------------|----------|
| `POLL_TICK_INTERVAL` | `30s` | Интервал фонового поллинга |
| `CLEANUP_INTERVAL` | `1h` | Интервал очистки устаревших `check_results` |
| `CLEANUP_RETENTION` | `168h` | Удалять `check_results` старше этого TTL (7 дней; Go duration, не `7d`) |
| `DATABASE_URL` | — | PostgreSQL DSN |
