# Operations

## Start

```bash
cp .env.example .env
# Set CERTBOT_EMAIL in .env
make certs
docker compose up -d --build
```

Prerequisites:

- DNS `A` record `aura1.example.com` → server IP
- Firewall: ports 53, 80, 443, 853 open

## Configure children's devices

Plain DNS: set DNS server to the host IP (port 53).

DoT (recommended for Android 9+): Private DNS hostname `aura1.example.com`.

## Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `UPSTREAM_1` | 1.1.1.1 | Primary upstream DNS |
| `UPSTREAM_2` | 8.8.8.8 | Secondary upstream DNS |
| `CACHE_TTL` | 30 | Max cache TTL in seconds |
| `DNS_PORT` | 53 | DNS listen port |
| `DOT_DOMAIN` | aura1.example.com | DoT hostname |
| `DOT_PORT` | 853 | DoT listen port |
| `CERTBOT_EMAIL` | — | Let's Encrypt email (required for `make certs`) |
| `PANEL_USER` | admin | Panel login |
| `PANEL_PASSWORD` | changeme | Panel password |
| `CLICKHOUSE_DB` | auradns | ClickHouse database |
| `CLICKHOUSE_USER` | auradns | ClickHouse user |
| `CLICKHOUSE_PASSWORD` | auradns | ClickHouse password |

## TLS certificate

Initial issuance:

```bash
make certs
```

Renewal runs automatically in the `certbot` container (every 12h check). On renewal, CoreDNS and nginx restart to load new certificates.

Verify TLS:

```bash
openssl s_client -connect aura1.example.com:853 -servername aura1.example.com
kdig @aura1.example.com +tls +tls-hostname=aura1.example.com example.com
```

## Backup

- SQLite: volume `auradns-data` → `/data/auradns.db`
- ClickHouse: volume `clickhouse-data`
- TLS certs: volume `certbot-conf`
- Rules snapshot: `./coredns/rules/policy.json`

## Troubleshooting

- DNS not filtering: check `policy.json` exists and panel synced rules
- No stats: verify ClickHouse is healthy (`docker compose ps`)
- Panel 401: check `PANEL_USER` / `PANEL_PASSWORD`
- DoT fails: ensure `make certs` completed and port 853 is open
- LE renewal fails: check port 80 reachable and `aura1.example.com` resolves to this host

## Prometheus

CoreDNS metrics available on port `9153`.
