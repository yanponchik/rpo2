# syntax=docker/dockerfile:1
# Сборка на glibc (bookworm); runtime тоже bookworm-slim — иначе Alpine/musl даёт «not found» для бинарника с CGO+sqlite.

# Фронт (Vite + React) - статика для Nginx
FROM node:20-bookworm-slim AS web
WORKDIR /web
COPY web/package.json ./
RUN npm install --no-audit --no-fund
COPY web/ ./
#собирает в проект в стат файлы 
RUN npm run build

# базовый образ для сборки Go
FROM golang:1.23-bookworm AS builder 
#устанавливает рабочую директорию внутри контейнера
WORKDIR /app 
ENV GOTOOLCHAIN=auto
#устанавливает инструменты для сборки

#//обновляет список пакетов и устанавливает необходимые пакеты
#/sqlite3 - это библиотека которая требует компиляции gcc при сборке go приложения
#удаление кэша
RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc libsqlite3-dev \
    && rm -rf /var/lib/apt/lists/*

# копирует go.mod и go.sum в контейнер
COPY go.mod go.sum ./

# скачивает зависимости в кэш (ускорение сборки повторные)
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download
# копирует все файлы из текущей директории в контейнер
COPY . .
# собирает приложение включает cgo для использования sqlite3 результат исполняемый  файл
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=1 go build -o /out/transport_card_api .

# базовый образ для запуска что поппадет в финальный образ
FROM debian:bookworm-slim AS runtime
# обновляет список пакетов и устанавливает необходимые пакеты
# ca-certificates - для сертификатов
# nginx - для веб-сервера
# openssl - для генерации сертификатов
# libsqlite3-0 - для sqlite3
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    nginx \
    openssl \
    libsqlite3-0 \
    && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /var/lib/nginx /app/data /etc/nginx/certs /run \
    && ln -sf /dev/stdout /var/log/nginx/access.log \
    && ln -sf /dev/stderr /var/log/nginx/error.log



COPY --from=web /web/dist /usr/share/nginx/html

# копирует сертификаты и конфигурацию nginx
COPY certs/server.crt /etc/nginx/certs/server.crt
COPY certs/server.key /etc/nginx/certs/server.key
COPY docker/nginx.conf /etc/nginx/nginx.conf
# копирует скрипт запуска
COPY docker/entrypoint.sh /entrypoint.sh
#
RUN sed -i 's/\r$//' /entrypoint.sh && chmod +x /entrypoint.sh

# копирует исполняемый файл из сборки
COPY --from=builder /out/transport_card_api /usr/local/bin/transport_card_api
# устанавливает права на исполняемый файл
RUN chmod +x /usr/local/bin/transport_card_api

# портирует порт 8888 контейнер ожидает запросы на этом порту
EXPOSE 8888
# запускает скрипт запуска
# /entrypoint.sh - скрипт запуска
ENTRYPOINT ["/entrypoint.sh"]
