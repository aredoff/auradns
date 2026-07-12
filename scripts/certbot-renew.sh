#!/bin/sh
set -e
trap exit TERM

while :; do
  certbot renew \
    --webroot -w /var/www/certbot \
    --deploy-hook /deploy.sh
  sleep 12h & wait $!
done
