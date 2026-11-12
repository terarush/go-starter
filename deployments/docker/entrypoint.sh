#!/bin/sh
set -eu

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
if [ -f "$SCRIPT_DIR/../../docker-compose.yml" ]; then
    cd "$SCRIPT_DIR/../.."
fi

if [ -x "/app/migrate" ] || [ -x "./migrate" ]; then
    MIGRATE_BIN="/app/migrate"
    [ -x "./migrate" ] && MIGRATE_BIN="./migrate"
    "$MIGRATE_BIN" up

    if [ "$#" -gt 0 ]; then
        exec "$@"
    fi
    exit 0
fi

if command -v docker >/dev/null 2>&1; then
    COMPOSE="docker compose"
    if ! docker compose version >/dev/null 2>&1; then
        COMPOSE="docker-compose"
    fi

    $COMPOSE run --rm migrate

    if [ "$#" -gt 0 ]; then
        exec "$@"
    else
        $COMPOSE up -d app-1 app-2 load-balancer
    fi
else
    echo "Neither migrate binary nor docker command found." >&2
    exit 1
fi
