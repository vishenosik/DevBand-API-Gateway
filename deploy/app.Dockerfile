FROM golang:1.27.3-alpine AS build
WORKDIR /src

RUN apk add --no-cache git curl bash
# BusyBox ash ignores args after sh -c "$(curl ...)", so pipe into sh -s.
RUN curl -fsSL https://taskfile.dev/install.sh | sh -s -- -d -b /usr/local/bin v3.54.0 \
    && task --version

COPY . .
RUN task build
RUN task goose:install

###
FROM alpine:3.21
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 65532 app

COPY --from=build /src/bin/goose /app/bin/goose
COPY --from=build /usr/local/bin/task /usr/local/bin/task

COPY --from=build --chown=app:app /src/bin/devband-api-gateway /app/devband-api-gateway
COPY --from=build /src/Taskfile.yaml /app/Taskfile.yaml
COPY --from=build /src/migrations/ /app/migrations/

COPY --chown=app:app migrations/ /app/migrations/
RUN chmod 755 /app/bin/goose

USER app

EXPOSE 8080

ENTRYPOINT ["/bin/sh", "-c", "task goose:up-all && exec /app/devband-api-gateway"]
