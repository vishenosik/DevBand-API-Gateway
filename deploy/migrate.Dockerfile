FROM golang:1.27.3-alpine AS build
ARG GOOSE_VERSION=v3.27.3
RUN go install github.com/pressly/goose/v3/cmd/goose@${GOOSE_VERSION}

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=build /go/bin/goose /usr/local/bin/goose
WORKDIR /migrations
COPY migrations/ ./
ENTRYPOINT ["goose", "-dir", "/migrations", "postgres"]