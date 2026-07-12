# Architecture

## Components

```mermaid
flowchart LR
    client[ClientDevices] --> coredns[CoreDNS auraguard]
    coredns -->|allow| upstream[Upstream DNS]
    coredns -->|block| sink[0.0.0.0]
    coredns -->|DNSEvents| clickhouse[(ClickHouse)]
    panel[panel] -->|writes| policy[policy.json]
    policy --> coredns
    panel -->|statsQueries| clickhouse
    panel --> db[(SQLite)]
```

| Service | Container | Purpose |
|---------|-----------|---------|
| `clickhouse` | auradns-clickhouse | DNS query logs and statistics |
| `coredns` | auradns-coredns | DNS filtering via `auraguard` plugin |
| `panel` | auradns-panel | shadcn UI, REST API, policy.json generation |

## DNS chain

1. Client sends DNS query to CoreDNS.
2. **auraguard** plugin reads `policy.json` and logs event to ClickHouse.
3. For A/AAAA: **block** → `0.0.0.0` / `::`, **allow** → forward → cache → upstream.
4. Other query types pass through without filtering.

## Shared policy engine

[`pkg/policy/`](../pkg/policy/) is used in:

- panel (`/api/evaluate`)
- `auraguard` plugin (DNS filtering)

Panel writes [`coredns/rules/policy.json`](../coredns/rules/policy.json) on rule changes. Auraguard reloads on every query (mtime check + background watcher).

## Data storage

- **SQLite** (`auradns-data` volume): rules, patterns, settings
- **ClickHouse** (`clickhouse-data` volume): query statistics
- **policy.json** (bind mount): policy snapshot for CoreDNS
