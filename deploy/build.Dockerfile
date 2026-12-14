FROM golang:1.27.3-alpine AS build-stage

WORKDIR /temp

# Install dependencies for Task
RUN apk add --no-cache curl bash git
# BusyBox ash ignores args after sh -c "$(curl ...)", so pipe into sh -s.
RUN curl -fsSL https://taskfile.dev/install.sh | sh -s -- -d -b /usr/local/bin v3.54.0 \
    && task --version

COPY Taskfile.yaml Taskfile.yaml

RUN task swagger:install-swag
RUN task lint:install-golangci-lint

FROM golang:1.27.3-alpine AS prod-stage

WORKDIR /app

COPY --from=build-stage /temp/bin/ /app/bin/

# Install dependencies for Task
RUN apk add --no-cache curl bash git
# BusyBox ash ignores args after sh -c "$(curl ...)", so pipe into sh -s.
RUN curl -fsSL https://taskfile.dev/install.sh | sh -s -- -d -b /usr/local/bin v3.54.0 \
    && task --version

RUN ls -a bin
RUN task --version
RUN ./bin/golangci-lint --version
RUN ./bin/swag --version
