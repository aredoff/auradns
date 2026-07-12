# AuraDNS

DNS parental control server with glob-based filtering, ClickHouse stats, and shadcn web UI.

## Quick start

```bash
cp .env.example .env
make docker-up
```

Open https://aura1.example.com (or your `DOT_DOMAIN`) — default credentials: `admin` / `changeme`.

Point children's devices DNS to the server IP on port 53.

## Stack

- **CoreDNS** + `auraguard` plugin — DNS filtering
- **SQLite** — rules and settings
- **ClickHouse** — query statistics
- **Go** — REST API
- **React + shadcn/ui** — web panel

## Docs

- [Architecture](docs/architecture.md)
- [Policy](docs/policy.md)
- [API](docs/api.md)
- [Operations](docs/operations.md)
