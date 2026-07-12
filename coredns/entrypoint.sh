#!/bin/sh
set -e

DOMAIN="${DOT_DOMAIN:-aura1.example.com}"
DOT_PORT="${DOT_PORT:-853}"
CERT="/etc/letsencrypt/live/${DOMAIN}/fullchain.pem"
KEY="/etc/letsencrypt/live/${DOMAIN}/privkey.pem"
COREFILE="/Corefile.runtime"

{
  echo ".:53 {"
  echo "    import common.corefile"
  echo "}"
  if [ -f "$CERT" ] && [ -f "$KEY" ]; then
    echo
    echo "tls://.:${DOT_PORT} {"
    echo "    tls ${CERT} ${KEY}"
    echo "    import common.corefile"
    echo "}"
  fi
} > "$COREFILE"

if [ ! -f "$CERT" ]; then
  echo "DoT disabled: TLS cert missing at ${CERT} (run: make certs)" >&2
fi

exec /coredns -conf "$COREFILE"
