FROM golang:1.21-alpine AS builder

WORKDIR /app

# Устанавливаем goose
RUN go install github.com/pressly/goose/v3/cmd/goose@latest

# Копируем go mod файлы
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/chat-api ./main.go

# Финальный образ
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata postgresql-client

WORKDIR /root/

# Копируем бинарник из builder
COPY --from=builder /app/chat-api .

# Копируем миграции
COPY --from=builder /app/migrations ./migrations

# Копируем скрипт инициализации
COPY --from=builder /app/scripts/init.sh ./init.sh
RUN chmod +x ./init.sh

# Копируем goose
COPY --from=builder /go/bin/goose /go/bin/goose

EXPOSE 8080

CMD ["./init.sh"]
