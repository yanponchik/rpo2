#!/bin/sh
set -e
mkdir -p /app/data

export DATABASE_PATH="${DATABASE_PATH:-/app/data/database.db}"
export LISTEN_ADDR="${LISTEN_ADDR:-:8080}" 
# DATABASE_PATH - путь к базе данных
# LISTEN_ADDR - порт по умолчанию 8080
# SWAGGER_HOST - хост по умолчанию localhost:8888
# SWAGGER_SCHEME - схема по умолчанию https
export SWAGGER_HOST="${SWAGGER_HOST:-localhost:8888}"
export SWAGGER_SCHEME="${SWAGGER_SCHEME:-https}"

/usr/local/bin/transport_card_api &
exec nginx -g "daemon off;"
