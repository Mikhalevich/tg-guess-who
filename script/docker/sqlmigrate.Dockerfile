FROM golang:1.27-alpine3.25 AS builder

WORKDIR /app

RUN GOBIN=/app go install github.com/rubenv/sql-migrate/...@v1.8.1

FROM alpine:3.25

WORKDIR /app/

COPY --from=builder /app/sql-migrate /app/sql-migrate
COPY script/db/migrations /app/script/db/migrations

ENTRYPOINT ["./sql-migrate", "up", "-config", "./config/dbconfig.yml"]
