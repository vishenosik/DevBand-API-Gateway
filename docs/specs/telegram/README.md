# Telegram-уведомления

Спецификация in-process уведомлений через Telegram Bot API.
Схема БД: [database.dbml](./database.dbml).

Политика mute / порога / одного раза на инцидент — в [alerting](../alerting/README.md).
Этот документ только про доставку в Telegram.

## Назначение

Отправлять сообщения в Telegram по событию `ServiceAlert` (`incident` / `recovery`).
Доставка выполняется **внутри** `devband-api-gateway` через in-process `pkg/eventbus`.
Webhook **не используется**: self-hosted gateway использует long poll и не требует публичного HTTPS.
Отдельный `telegram-gw` и Kafka **не используются**.

## Модель данных

Две независимые сущности (без FK между собой):

1. **`telegram_chats`** — получатели (`chat_id` unique). Создаются только командой `/start <key>`.
2. **`telegram_templates`** — тела сообщений на Go `text/template`, ключ `purpose` (минимум `status_changed`). Дефолтный шаблон сидируется миграцией.

Токен бота живёт только в `TELEGRAM_BOT_TOKEN`. Offset long polling хранится в памяти процесса.

Подробности полей, enum и индексов — в [database.dbml](./database.dbml).

## Онбординг чатов

ACL — секрет из конфига `TELEGRAM_SUBSCRIBE_KEY`, не из БД и не из REST/GraphQL.

Пустой ключ — **fail closed**: любой `/start` отклоняется («подписка не настроена»).
Ключ не логировать (ни из конфига, ни из payload пользователя).

Команды (long polling `getUpdates`, offset в памяти процесса):

| Команда | Поведение |
|---------|-----------|
| `/start <key>` | Если ключ совпал (`subtle.ConstantTimeCompare`) — upsert чата (`enabled=true`), ответ «подписан». Без ключа или с неверным — чат **не** создавать, одна формулировка «неверный ключ». |
| `/stop` | Без ключа: `enabled=false` только если чат уже есть, ответ «отписан». |

Payload после `/start` — это и deep link `https://t.me/<bot>?start=<key>` (Telegram кладёт параметр в аргумент команды). Парсить и `/start@botname <key>`.

Повторный `/start <key>` — идемпотентный upsert (`enabled=true`).

Прочие апдейты игнорировать. В группах бот видит команды, если privacy mode выключен у BotFather или бота добавили как админа.

## Runtime-поток

```mermaid
sequenceDiagram
    participant Poller
    participant Bus as eventbus
    participant Alerting
    participant TG as TelegramNotifier
    participant Updates as getUpdates loop
    participant DB as PostgreSQL
    participant API as Telegram Bot API

    Poller->>Bus: ServiceStateUpdated
    Bus->>Alerting: evaluate policy
    Alerting->>Bus: ServiceAlert
    Bus->>TG: NotifyAlert(event)

    TG->>DB: template purpose=status_changed (enabled)
    TG->>TG: text/template.Execute(body, event)
    TG->>DB: list chats (enabled, not deleted)
    loop каждый chat
        TG->>API: sendMessage(chat_id, text)
    end

    loop long poll
        Updates->>API: getUpdates(offset, timeout)
        API-->>Updates: /start KEY / /stop
        Updates->>DB: upsert/disable chats
    end
```

## REST API

Префикс `/api/telegram`. Ручного `POST /chats` **нет**.

### Бот

| Метод | Путь | Описание |
|-------|------|----------|
| `GET` | `/api/telegram/bot` | `configured` из env; если токен задан — `getMe` (`bot_username` / `bot_id`). Токен **не возвращается** |
| `POST` | `/api/telegram/bot/validate` | Строгая проверка токена через `getMe` |

### Чаты (получатели)

| Метод | Путь | Описание |
|-------|------|----------|
| `GET` | `/api/telegram/chats` | Список чатов |
| `PATCH` | `/api/telegram/chats/{id}` | Только `enabled` |
| `DELETE` | `/api/telegram/chats/{id}` | Soft delete |

### Шаблоны

| Метод | Путь | Описание |
|-------|------|----------|
| `GET` | `/api/telegram/templates` | Список шаблонов |
| `GET` | `/api/telegram/templates/{purpose}` | Один шаблон по purpose |
| `PUT` | `/api/telegram/templates/{purpose}` | Создать/обновить body и `enabled` |
| `POST` | `/api/telegram/templates/{purpose}/preview` | Превью: sample event → отрендеренный текст |

## Переменные шаблона

Данные для `text/template` — поля `ServiceAlert` (+ удобные производные):

| Переменная | Тип / источник | Описание |
|------------|----------------|----------|
| `.EventID` | `uuid.UUID` | ID события |
| `.ServiceID` | `uuid.UUID` | ID сервиса |
| `.ServiceName` | `string` | Имя сервиса |
| `.Status` | `healthy\|degraded\|down\|unknown` | Новый статус (для recovery — `healthy`) |
| `.PreviousStatus` | то же | Предыдущий / инцидентный статус |
| `.Severity` | `string` | Уровень (напр. `warn`) |
| `.FailedProbes` | `[]string` | Неуспешные пробы |
| `.ActiveProbe` | `string` | Активная (успешная) проба |
| `.CheckedAt` | `time.Time` | Момент проверки |
| `.ConsecutiveFailures` | `int32` | Ошибок подряд |
| `.IsRecovery` | `bool` *(derived)* | `Kind == recovery` |
| `.IsDown` | `bool` *(derived)* | `Status == down` |
| `.FailedProbesList` | `string` *(derived)* | `FailedProbes` через `", "` |

Пример шаблона (`purpose = status_changed`):

```
{{- if .IsRecovery -}}
✅ {{.ServiceName}}: восстановлен ({{.PreviousStatus}} → {{.Status}})
{{- else -}}
⚠️ {{.ServiceName}}: {{.PreviousStatus}} → {{.Status}} ({{.Severity}})
{{- if .FailedProbes -}}
Недоступно: {{.FailedProbesList}}
{{- end -}}
{{- if .ActiveProbe -}}
Активная проба: {{.ActiveProbe}}
{{- end -}}
{{- end }}
Проверка: {{.CheckedAt.Format "2006-01-02 15:04:05 MST"}}
```

Синтаксис — стандартный Go [`text/template`](https://pkg.go.dev/text/template).
При ошибке парсинга/рендера отправка для события пропускается с логом ошибки (без паники).

## Конфигурация

| Переменная | Описание |
|------------|----------|
| `TELEGRAM_BOT_TOKEN` | Токен BotFather. Пустой — бот не работает. Не отдаётся через REST/GraphQL и не логируется |
| `TELEGRAM_SUBSCRIBE_KEY` | Секрет для `/start`. Пустой — подписка отклоняется |

Токен и ключ не отдаются через REST/GraphQL.

## Безопасность

- `TELEGRAM_BOT_TOKEN` — единственный источник токена (env). В БД, API и логах токена нет.
- Ошибки Telegram API логировать без токена в URL (не писать полный `bot{token}` в лог).
- `TELEGRAM_SUBSCRIBE_KEY` не логировать и не показывать в UI.
