# DevBand API Gateway

Self-hosted API gateway for [DevBand](https://github.com/vishenosik/DevBand): GraphQL, REST, WebSocket, health-check polling, wiki, duty calendar, Web Push, and Telegram.

Run it on your own machine. Pair it with the frontend at [github.com/vishenosik/DevBand](https://github.com/vishenosik/DevBand).

## Role

| Component | Purpose |
| --------- | ------- |
| **DevBand** | Client web app (Vue) |
| **devband-api-gateway** *(this repository)* | GraphQL / REST / WebSocket, polling, wiki, duty, Web Push, Telegram |
| **PostgreSQL** | Monitoring config, subscriptions, Telegram settings, wiki, duty |
| **MinIO / S3** | Image and file object storage |

Details: [docs/specs/architecture.md](docs/specs/architecture.md).

## Features

- **GraphQL API** — CRUD for services, hosts, endpoints, groups, wiki, and duty calendar; read health state and check history
- **Background poller** — HTTP GET probes for every `(host × endpoint)` pair
- **Status aggregation** — `HEALTHY` / `DEGRADED` / `DOWN` / `UNKNOWN`
- **WebSocket** — realtime dashboard updates
- **Web Push** — browser push on `ServiceAlert` (VAPID)
- **Telegram** — chat messages via Go `text/template`
- **Wiki** — nested sections and documents
- **Duty calendar** — on-call members, assignments, vacations, holidays
- **PostgreSQL** — configuration, states, subscriptions, bot settings
- **S3 / MinIO** — media upload and download

## Stack

- Go 1.27
- [gqlgen](https://github.com/99designs/gqlgen) — GraphQL
- [chi](https://github.com/go-chi/chi) — HTTP router
- [pgx](https://github.com/jackc/pgx) + [sqlc](https://sqlc.dev/) — PostgreSQL
- [goose](https://pressly.github.io/goose/) — migrations
- [Task](https://taskfile.dev/) — build and development automation

## Monitoring model

Each **service** has independent lists of **hosts** and **endpoints**.
Polling covers every pair `(host, endpoint)`:

```
GET {host.value}{endpoint.path}
```

| Status | Condition |
|--------|-----------|
| `DOWN` | All probes failed |
| `DEGRADED` | At least one probe succeeded, but not all |
| `HEALTHY` | All probes succeeded |

Spec: [docs/specs/polling/](docs/specs/polling/).

## Quick start (self-host / local)

### Requirements

- Go 1.27+
- [Task](https://taskfile.dev/installation/)
- Docker or Podman (PostgreSQL, MinIO, and Keycloak)

### 1. Environment

Copy the example file and adjust values:

```bash
cp .env.example .env
```

See [.env.example](.env.example) for DevBand defaults. There are no org-specific hosts or secrets in the example.

### 2. PostgreSQL, MinIO, and Keycloak

```bash
task compose:up
```

This starts a **project-local** compose stack (`devband`): PostgreSQL, MinIO, Keycloak, and a one-shot realm import. Default local flow is **HTTP** — gateway `:8080`, Keycloak `:8155`. TLS via Caddy is optional (`docker compose --profile tls`) and needs your own `deploy/certs/cert.pem` and `deploy/certs/key.pem`.

On a fresh Postgres volume, init creates the `keycloak` database (`deploy/postgres/init/02-init-keycloak.sh`). If `postgres_data` already exists, create that role and database once:

```bash
docker compose -p devband-api-gateway-dev -f deploy/dev.compose.yml exec postgres \
  psql -U postgres -c "CREATE ROLE keycloak WITH LOGIN PASSWORD 'keycloak'; CREATE DATABASE keycloak OWNER keycloak;"
```

**keycloak-config-cli** applies `deploy/keycloak/devband.yaml`: public SPA client, PKCE, redirect `KEYCLOAK_SPA_ORIGIN/*`, client roles `services.viewer` / `services.editor` / `admin` / `wiki.viewer` / `wiki.editor` / `duty.viewer` / `duty.editor`. Existing clients are not deleted. After changing the YAML, run `task compose:up` again (recreates `keycloak-config`).

Empty `KEYCLOAK_URL` in `.env` leaves JWT auth off even if Keycloak is running. Assign client roles to users in the Keycloak admin console (`http://localhost:8155`, realm `devband`).

### 3. Migrations

```bash
task goose:up-all
```

### 4. Run

Live reload (rebuild on `.go` / `.env` changes):

```bash
task run-dev
```

One-shot production-mode binary:

```bash
task run
```

The service listens on `http://localhost:8080`:

| Endpoint | Description |
|----------|-------------|
| `GET /api/service/healthz` | Liveness (`{"status":"ok"}`) |
| `GET /api/service/build` | Build metadata |
| `GET /api/service/auth` | Public identity-provider settings for the SPA (`provider`, `url`, `realm`, `client_id`; empty `provider` disables login) |
| `GET /api/service/keycloak` | Legacy Keycloak-only settings (`url`, `realm`, `client_id`; empty `url` disables login) |
| `POST /api/graphql` | GraphQL API |
| `GET /ui/playground` | GraphQL Playground (`APP_ENV != production`) |
| `GET /api/push/vapid-public-key` | Public VAPID key |
| `POST /api/push/subscriptions` | Web Push subscribe |
| `DELETE /api/push/subscriptions` | Web Push unsubscribe |
| `GET /api/telegram/bot` | Telegram bot status (`configured`, never the token) |
| `POST /api/telegram/bot/validate` | Validate token from env via getMe |
| `GET /api/telegram/chats` | Subscribed chats |
| `GET /ws` | Dashboard WebSocket |
| `POST /api/media/{kind}` | Upload media (`kind` = `images` or `files`; `multipart/form-data`, field `file`, max 8 MB) |
| `GET /api/media/{kind}/{key}` | Download media from the matching bucket |

### Self-host with the published image

GitHub Actions publish the app image to GHCR (no deploy jobs):

```text
ghcr.io/vishenosik/devband-api-gateway:latest   # main
ghcr.io/vishenosik/devband-api-gateway:dev      # dev
ghcr.io/vishenosik/devband-api-gateway:vX.Y.Z   # git tags
```

`deploy/prod.compose.yml` is a **local self-host example**. It is not used by CI. The published image runs migrations on start, then the gateway.

```bash
docker compose -f deploy/prod.compose.yml --env-file .env up -d
```

## GraphQL API

Schema: [internal/interface/api/graphql/schema/schema.graphqls](internal/interface/api/graphql/schema/schema.graphqls).

**Queries:** `services`, `service`, `service_by_name`, `service_state`, `latest_check_results`, `services_availability`

Hosts and endpoints are fields on `Service` (`hosts`, `endpoints`, `state`). There are no standalone host/endpoint queries or mutations.

**Mutations:** `create_service`, `update_service`, `delete_service`

```graphql
mutation {
  create_service(input: {
    name: "payments-api"
    description: "Payments API"
    ping_timeout_ms: 5000
    poll_interval_sec: 30
    hosts: [{ value: "https://api.example.com" }]
    endpoints: [{ name: "health", path: "/health" }]
  }) {
    service { id name hosts { id value } endpoints { id name path } }
    errors { message code }
  }
}
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `HTTP_ADDR` | `8080` | HTTP server port |
| `APP_ENV` | `development` | `development` / `production` |
| `DATABASE_URL` | — | PostgreSQL DSN (`postgres://devband:devband@localhost:5432/devband?sslmode=disable`) |
| `POLL_TICK_INTERVAL` | `30s` | Background polling interval |
| `CLEANUP_INTERVAL` | `1h` | Interval for deleting stale `check_results` |
| `CLEANUP_RETENTION` | `168h` | Delete `check_results` older than this TTL (7 days; Go duration, not `7d`) |
| `VAPID_PUBLIC_KEY` | — | Public VAPID key |
| `VAPID_PRIVATE_KEY` | — | Private VAPID key |
| `VAPID_SUBJECT` | `ops@example.com` | VAPID subject |
| `NOTIFY_GRPC_ADDR` | — | Notify gRPC address (`host:port`); empty keeps only in-process web push |
| `NOTIFY_GRPC_INSECURE` | `true` | Skip TLS when talking to notify gRPC (internal mesh) |
| `NOTIFY_API_KEY` | — | Caller-service API key (`ntf_…`); not logged |
| `NOTIFY_AMQP_URL` | — | RabbitMQ AMQP URL for notify push delivery; not logged |
| `TELEGRAM_BOT_TOKEN` | — | BotFather token; never returned via API or logged |
| `TELEGRAM_SUBSCRIBE_KEY` | — | Secret for `/start` on the bot; empty rejects subscriptions |
| `DUTY_TIMEZONE` | `UTC` | Timezone for the duty calendar and morning reminder |
| `DUTY_NOTIFY_AT` | `09:00` | Local time for the daily “you are on duty” message (`HH:MM`) |
| `S3_ENDPOINT` | — | S3-compatible API URL (`http://localhost:9000` for MinIO) |
| `S3_REGION` | `us-east-1` | S3 region |
| `S3_IMAGES_BUCKET` | — | Images bucket; empty disables image uploads |
| `S3_FILES_BUCKET` | — | Files bucket; empty disables file uploads |
| `S3_ACCESS_KEY` | — | Access key; not logged |
| `S3_SECRET_KEY` | — | Secret key; not logged |
| `S3_USE_PATH_STYLE` | `true` | Path-style URLs (required for MinIO) |
| `AUTH_PROVIDER` | `keycloak` | Identity provider: `keycloak`, `zitadel`, or `disabled` (forces auth off) |
| `KEYCLOAK_URL` | — | Keycloak base URL (issuer); empty disables JWT auth when provider is `keycloak` |
| `KEYCLOAK_REALM` | `devband` | Realm |
| `KEYCLOAK_CLIENT_ID` | `devband` | Public SPA client (`aud` / `azp`) |
| `KEYCLOAK_SPA_ORIGIN` | `http://localhost:5173` | SPA origin: redirect URI and rootUrl for config-cli |
| `KEYCLOAK_INSECURE_SKIP_VERIFY` | `false` | Skip TLS verification when discovering JWKS |
| `ZITADEL_URL` | — | Zitadel instance URL (OIDC issuer); required when `AUTH_PROVIDER=zitadel` |
| `ZITADEL_ORG_ID` | — | Optional org id exposed to the SPA (`realm` in `/api/service/auth`) for org-scoped scopes |
| `ZITADEL_CLIENT_ID` | `devband` | User Agent application client id |
| `ZITADEL_INSECURE_SKIP_VERIFY` | `false` | Skip TLS verification when discovering JWKS |

Generate VAPID keys:

```bash
npx web-push generate-vapid-keys --json
```

## Development

```bash
task --list                    # all tasks

task build-dev                 # build to bin/devband-api-gateway
task run-dev                   # build and run with live reload (Air)
task run                       # production-mode binary

task compose:up                # PostgreSQL + MinIO + Keycloak
task compose:down              # stop containers
task goose:up-all              # migrations

task sqlc:generate             # sqlc
task gqlgen:generate           # gqlgen

task test:run-unit-tests       # unit tests
task lint:run                  # golangci-lint
task lint:format:run           # gofumpt + gci
task ci                        # lint then unit tests
```

### Project layout

Onion architecture. Directory canon: [docs/specs/structure.yaml](docs/specs/structure.yaml).

```
cmd/devband-api-gateway/   # Entry point
internal/
  app/                     # Use cases, wrappers
  config/                  # env / .env
  domain/                  # Entities, ports, errors
  infrastructure/          # PostgreSQL, prober, webpush, telegram, S3
  interface/api/           # GraphQL, REST, WebSocket
migrations/                # goose
sql/queries/               # sqlc
deploy/                    # Docker Compose (local / self-host)
docs/specs/                # Architecture and feature specs
```

### Code generation

- **sqlc** — do not edit `internal/infrastructure/db/sqlc/`; after SQL/migrations: `task sqlc:generate`
- **gqlgen** — do not edit `internal/interface/api/graphql/generated/`; after schema: `task gqlgen:generate`

## CI / images

GitHub Actions (CI and GHCR publish only; no remote deploy):

- [.github/workflows/ci.yml](.github/workflows/ci.yml) — lint and unit tests via Task
- [.github/workflows/image.yml](.github/workflows/image.yml) — publish `ghcr.io/${{ github.repository }}` (`latest` on `main`, `dev` on `dev`, or the git tag)

Local image tasks: `task image:login`, `task image:build`, `task image:publish`.

## Docs

| File | Description |
|------|-------------|
| [docs/specs/architecture.md](docs/specs/architecture.md) | Platform and gateway architecture |
| [docs/specs/structure.yaml](docs/specs/structure.yaml) | Directory structure |
| [polling](docs/specs/polling/README.md) | Monitoring / polling |
| [push](docs/specs/push/README.md) | Web Push |
| [telegram](docs/specs/telegram/README.md) | Telegram notifications |
| [docs/postman/devband-api-gateway.postman_collection.json](docs/postman/devband-api-gateway.postman_collection.json) | Postman |
