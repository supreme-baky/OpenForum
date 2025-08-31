# Используем официальный Go образ для сборки
FROM golang:1.24-alpine AS builder

# Устанавливаем необходимые пакеты для сборки
RUN apk add --no-cache git ca-certificates

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем go.mod и go.sum для кэширования зависимостей
COPY go.mod go.sum ./

# Загружаем зависимости
RUN go mod download

# Копируем весь исходный код
COPY . .

# Собираем приложение согласно требованиям проекта
RUN CGO_ENABLED=0 GOOS=linux go build -o 1337b04rd ./cmd/main.go

# Финальный образ
FROM alpine:latest

# Устанавливаем ca-certificates для HTTPS запросов к Rick and Morty API
RUN apk --no-cache add ca-certificates

WORKDIR /app

# Копируем скомпилированное приложение из builder образа
COPY --from=builder /app/1337b04rd .
COPY ./internal/adapters/database/migrations ./internal/adapters/database/migrations
# Копируем веб-шаблоны
COPY templates /app/templates

# Открываем порт по умолчанию
EXPOSE 8080

# Команда запуска
CMD ["./1337b04rd"]