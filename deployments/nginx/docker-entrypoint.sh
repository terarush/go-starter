#!/bin/sh
set -eu

CONF="${NGINX_CONF:-/etc/nginx/conf.d/default.conf}"
RAW_UPSTREAM="${BACKEND_UPSTREAM:-app-1:8080,app-2:8080}"

if [ -f "$CONF" ]; then
  clean_list=$(echo "$RAW_UPSTREAM" | tr ',' ' ')
  UPSTREAMS=""
  for s in $clean_list; do
    UPSTREAMS="${UPSTREAMS}    server ${s} max_fails=2 fail_timeout=20s;\n"
  done
  awk -v r="$(printf "%b" "$UPSTREAMS")" '{gsub(/__BACKEND_UPSTREAM__/, r)}1' "$CONF" > "${CONF}.tmp" && mv "${CONF}.tmp" "$CONF"
fi

exec nginx -g 'daemon off;'
