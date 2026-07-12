#!/bin/sh
set -e

DOMAIN="${DOT_DOMAIN:-aura1.example.com}"
CERT_PATH="/etc/letsencrypt/live/${DOMAIN}/fullchain.pem"

export DOT_DOMAIN="${DOMAIN}"

envsubst '${DOT_DOMAIN}' < /etc/nginx/templates/http.conf > /etc/nginx/conf.d/00-http.conf

if [ -f "${CERT_PATH}" ]; then
  envsubst '${DOT_DOMAIN}' < /etc/nginx/templates/https.conf > /etc/nginx/conf.d/01-https.conf
fi

exec nginx -g 'daemon off;'
