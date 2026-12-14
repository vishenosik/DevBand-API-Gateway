# Архитектура DevBand API Gateway

Документ описывает роль сервиса в платформе DevBand и внутренние функциональные области.
Исходная схема экосистемы: [devband.excalidraw](../src/devband.excalidraw).

## Компоненты платформы

| Компонент | Назначение |
|-----------|------------|
| **DevBand** | Клиентское веб-приложение (Vue). Единственный потребитель внешнего API. |
| **devband-api-gateway** *(этот репозиторий)* | API Gateway + мониторинг: GraphQL/REST/WebSocket, health-check polling, in-process политика алертов и доставка (Web Push, Telegram). |
| **PostgreSQL** | Хранение конфигурации мониторинга, состояний проверок, `alert_states`, push-подписок и настроек Telegram. |

Транспорт событий — in-process [`pkg/eventbus`](../../pkg/eventbus/bus.go). Kafka и отдельный notifications service в runtime **не используются**.

## Потоки данных

```mermaid
flowchart LR
    Client --> frontend["DevBand"]
    frontend --> GW["devband-api-gateway"]
    GW --> postgres[(PostgreSQL)]

    subgraph GW_internal["внутри gateway"]
        poller[Poller]
        alerting[Alerting]
        push[Web Push]
        tg[Telegram]
        ws[WebSocket]
        bus[eventbus]
    end

    poller -->|"ServiceStateUpdated"| bus
    bus --> ws
    bus --> alerting
    alerting -->|"ServiceAlert"| bus
    bus --> push
    bus --> tg
```

Кратко по in-process доставке:

1. Poller на каждый тик публикует `ServiceStateUpdated` (для WebSocket) и при смене статуса — `ServiceStatusChanged`.
2. Alerting слушает `ServiceStateUpdated`, применяет mute / порог / один раз на инцидент и публикует `ServiceAlert`.
3. Web Push и Telegram слушают только `ServiceAlert`.
4. WebSocket получает realtime-обновление дашборда с каждого `ServiceStateUpdated`.

## Модель мониторинга

### Конфигурация

```mermaid
flowchart TD
    Service --> endpoints["endpoints<br/>(список)"]
    Service --> hosts["hosts<br/>(плоский список)"]

    endpoints --> ep1["ping<br/>/api/v4/ping"]
    endpoints --> ep2["health<br/>/api/v1/health"]

    hosts --> h1["domain<br/>api.example.com"]
    hosts --> h2["standby<br/>standby.example.com"]
    hosts --> h3["ip<br/>192.168.1.10:8080"]
```

Hosts и endpoints **не связаны** друг с другом — оба принадлежат сервису независимо.
Порядок поллинга — комбинации `(host × endpoint)` по `sort_order` хостов.

### Алгоритм поллинга

1. Сформировать список хостов по `sort_order`.
2. Сформировать список эндпоинтов.
3. Для каждой пары `(host, endpoint)` выполнить `GET {host.value}{endpoint.path}`.
4. Агрегировать:
   - **down** — все пробы недоступны;
   - **degraded** — успешна хотя бы одна, но не все;
   - **healthy** — все пробы успешны.

## Функциональные области

Спецификации лежат в отдельных папках — каждая только про свой функционал:

| Папка | Функционал |
|-------|------------|
| [polling/](./polling/) | Health-check, конфигурация сервисов, `ServiceStateUpdated` / `ServiceStatusChanged` |
| [alerting/](./alerting/) | Mute, порог ошибок подряд, один алерт на инцидент, `ServiceAlert` |
| [push/](./push/) | Browser Web Push (VAPID), подписки |
| [telegram/](./telegram/) | Telegram Bot API, long poll `/start <key>`, чаты, шаблоны `text/template` |

Структура директорий кода: [structure.yaml](./structure.yaml).
