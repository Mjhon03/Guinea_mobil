FROM golang:1.24 AS builder

WORKDIR /workspace

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /workspace/bin/server .

RUN CGO_ENABLED=0 GOOS=linux go build -tags postgres -ldflags="-s -w" -o /workspace/bin/migrate github.com/golang-migrate/migrate/v4/cmd/migrate

FROM alpine:3.20 AS runtime

RUN apk add --no-cache ca-certificates postgresql-client

WORKDIR /app

COPY --from=builder /workspace/bin/server /app/server

COPY --from=builder /workspace/bin/migrate /app/migrate

COPY db/migrations /app/db/migrations

COPY docker/app-entrypoint.sh /app/app-entrypoint.sh

RUN chmod +x /app/app-entrypoint.sh

EXPOSE 8080

ENTRYPOINT ["/app/app-entrypoint.sh"]

