FROM golang:1.27-alpine3.25 AS builder

WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=vendor -a -installsuffix cgo -ldflags="-w -s" -o ./bin/bot cmd/bot/main.go

FROM alpine:3.25

WORKDIR /app/

COPY --from=builder /app/bin/bot /app/bot

ENTRYPOINT ["./bot", "-config", "./config/config-bot.yaml"]
