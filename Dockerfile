# Stage 1: Build
FROM golang:1.25-alpine AS builder

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем файлы зависимостей и скачиваем их
# Это делается отдельным шагом для кэширования слоев Docker
COPY go.mod go.sum ./
RUN go mod download

# Копируем остальные исходники
COPY . .

# Сборка статического бинарника
# CGO_ENABLED=0 — отключает зависимости от системных библиотек C
# -ldflags="-s -w" — уменьшает размер файла, убирая отладочную информацию
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main ./cmd/api/main.go

# Stage 2: Run
FROM alpine:latest

# Устанавливаем ca-certificates на случай, если твой Go-код 
# будет делать HTTPS запросы (например, к Mapbox API)
RUN apk --no-cache add ca-certificates

WORKDIR /app

# Копируем скомпилированный файл из стадии builder
COPY --from=builder /app/main .

# Убеждаемся, что файл имеет права на выполнение
RUN chmod +x ./main

# Создаем папку для загрузок внутри контейнера
RUN mkdir -p uploads/photos

EXPOSE 8080

# Запускаем приложение
CMD ["./main"]