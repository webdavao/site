#!/bin/sh
set -e

data="${PB_DATA_DIR:-/pb_data}"

/app/webdavao-site migrate up --dir "$data"

if [ -n "$PB_SUPERUSER_EMAIL" ] && [ -n "$PB_SUPERUSER_PASSWORD" ]; then
  /app/webdavao-site superuser upsert "$PB_SUPERUSER_EMAIL" "$PB_SUPERUSER_PASSWORD" --dir "$data"
fi

exec /app/webdavao-site serve --http "0.0.0.0:${PORT:-8090}" --dir "$data" --publicDir /app/pb_public "$@"
