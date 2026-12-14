# Политика алертов

Общая политика mute / порога / одного уведомления на инцидент для Web Push и Telegram.
Доставка выполняется **внутри** `devband-api-gateway` по in-process шине `pkg/eventbus`.
Отдельный notifications service и Kafka **не используются**.

## Зачем не StatusChangedEvent

`ServiceStatusChanged` публикуется **только при смене** статуса. Порог «N ошибок подряд» нельзя повесить на это событие: при `down → down` его нет.

Политика смотрит **каждый** цикл поллинга через `ServiceStateUpdated`.

```mermaid
flowchart TD
    Poller --> StateUpdated["ServiceStateUpdated"]
    Poller --> StatusChanged["ServiceStatusChanged"]
    StateUpdated --> Hub[WebSocket]
    StateUpdated --> Alerting
    Alerting -->|"incident / recovery"| ServiceAlert
    ServiceAlert --> Push
    ServiceAlert --> Telegram
```

WebSocket по-прежнему слушает `ServiceStateUpdated`. Push и Telegram слушают только `ServiceAlert`.

## Конфиг на сервисе

Поля `services`:

| Поле | Тип | Default | Смысл |
|------|-----|---------|-------|
| `alerts_muted` | bool | false | Постоянный mute |
| `alerts_muted_until` | timestamptz | null | Mute до момента |
| `alert_after_failures` | int | **1** | Порог `consecutive_failures` |

Muted, если `alerts_muted || (alerts_muted_until != null && now < alerts_muted_until)`.

## Runtime-состояние

Таблица `alert_states` (одна строка на сервис, переживает рестарт):

| Поле | Смысл |
|------|-------|
| `service_id` | PK |
| `incident_status` | `down` / `degraded` на момент инцидента |
| `notified_at` | Алерт по инциденту уже ушёл |

## Алгоритм

На каждое `ServiceStateUpdated`:

1. Загрузить service + current `service_states` + `alert_states`.
2. `healthy` / `unknown`: если `notified_at` есть и не muted — опубликовать **recovery**, очистить state. Если не нотифицировали — просто очистить (флап ниже порога без recovery).
3. `down` / `degraded`: если `consecutive_failures < alert_after_failures` — выход.
4. Если `notified_at` уже есть — выход (один раз на инцидент, в том числе `degraded → down`).
5. Если muted — выход **без** `notified_at`, чтобы после unmute следующий тик отправил.
6. Иначе опубликовать **incident**, записать `notified_at`.

## Событие ServiceAlert

Топик/имя события: `service.alert`. Поля как у `StatusChangedEvent`, плюс:

| Поле | Описание |
|------|----------|
| `Kind` | `incident` или `recovery` |
| `ConsecutiveFailures` | Текущее значение счётчика |
| `FailedProbes` / `ActiveProbe` | Из `latestCheckResults` на момент отправки |

Вне скоупа v1: exponential backoff, `alert_on_degraded`, зависимости сервисов.
