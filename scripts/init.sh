#!/bin/sh

# Ждем готовности PostgreSQL
echo "Waiting for PostgreSQL to be ready..."
until pg_isready -h postgres -p 5432 -U postgres; do
  sleep 1
done

echo "PostgreSQL is ready!"

# Запускаем миграции
echo "Running migrations..."
/go/bin/goose -dir /root/migrations postgres "host=postgres port=5432 user=postgres password=postgres dbname=chatdb sslmode=disable" up

echo "Migrations completed!"

# Запускаем приложение
exec /root/chat-api
