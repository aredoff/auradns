#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

if [ -f .env ]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
fi

DOT_DOMAIN="${DOT_DOMAIN:-aura1.example.com}"
CERTBOT_EMAIL="${CERTBOT_EMAIL:-}"

if [ -z "${CERTBOT_EMAIL}" ]; then
  echo "CERTBOT_EMAIL is required in .env" >&2
  exit 1
fi

docker compose up -d nginx

docker compose run --rm --entrypoint certbot certbot certonly \
  --webroot -w /var/www/certbot \
  -d "${DOT_DOMAIN}" \
  --email "${CERTBOT_EMAIL}" \
  --agree-tos \
  --no-eff-email

docker compose restart nginx
docker compose up -d --build coredns certbot

echo "Certificate issued for ${DOT_DOMAIN}"
