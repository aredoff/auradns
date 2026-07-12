#!/usr/bin/env bash
set -euo pipefail

DNS_SERVER="${DNS_SERVER:-127.0.0.1}"
DNS_PORT="${DNS_PORT:-53}"
COUNT="${COUNT:-1000}"
QTYPE="${QTYPE:-A}"

DOMAINS=(
  google.com
  test.google.com
  facebook.com
  youtube.com
  instagram.com
  twitter.com
  tiktok.com
  amazon.com
  wikipedia.org
  github.com
  reddit.com
  netflix.com
  spotify.com
  discord.com
  twitch.tv
  example.com
  news.by
  shop.by
  mail.ru
  yandex.ru
)

ok=0
fail=0
blocked=0
allowed=0
start_ms=$(date +%s%3N)

for ((i = 1; i <= COUNT; i++)); do
  domain="${DOMAINS[$(( (i - 1) % ${#DOMAINS[@]} ))]}"

  if ! answer=$(dig "@${DNS_SERVER}" -p "${DNS_PORT}" "${domain}" "${QTYPE}" +short +time=2 +tries=1 2>/dev/null); then
    ((fail++)) || true
    continue
  fi

  ((ok++)) || true

  if [[ "${answer}" == "0.0.0.0" || "${answer}" == "::" ]]; then
    ((blocked++)) || true
  else
    ((allowed++)) || true
  fi

  if (( i % 100 == 0 )); then
    echo "progress: ${i}/${COUNT}"
  fi
done

end_ms=$(date +%s%3N)
elapsed_ms=$((end_ms - start_ms))

echo
echo "DNS load test complete"
echo "  server:   ${DNS_SERVER}:${DNS_PORT}"
echo "  queries:  ${COUNT}"
echo "  domains:  ${#DOMAINS[@]} (rotating)"
echo "  ok:       ${ok}"
echo "  fail:     ${fail}"
echo "  allowed:  ${allowed}"
echo "  blocked:  ${blocked}"
echo "  elapsed:  ${elapsed_ms} ms"
echo "  qps:      $(awk "BEGIN { printf \"%.1f\", ${COUNT} / (${elapsed_ms} / 1000) }")"
