# API

Base URL: `https://<DOT_DOMAIN>/api`

Authentication: HTTP Basic Auth (`PANEL_USER` / `PANEL_PASSWORD`). `/api/health` is public.

## Rules

| Method | Path | Description |
|--------|------|-------------|
| GET | `/rules` | List rules `?page=1&limit=20` |
| POST | `/rules` | Create rule `{action, patterns[]}` |
| GET | `/rules/{id}` | Get rule |
| PATCH | `/rules/{id}` | Update rule `{action?, patterns?, enabled?, position?}` |
| DELETE | `/rules/{id}` | Delete rule |
| PUT | `/rules/reorder` | Reorder `{ids: [3,1,2]}` |
| GET | `/evaluate?domain=` | Test domain against policy |

## Settings

| Method | Path | Description |
|--------|------|-------------|
| GET | `/settings` | Get settings |
| PATCH | `/settings` | Update `{default_action: "deny"}` |

## Statistics

Time range: use `from` + `to` (RFC3339, priority), or `hours`, or `days` (default 7).

| Method | Path | Query params |
|--------|------|--------------|
| GET | `/stats` | `from`/`to` or `hours=24` or `days=7` — time series with auto interval |
| GET | `/stats/summary` | `from`/`to` or `hours=24` or `days=7` |
| GET | `/stats/top` | `from`/`to` or `hours=24` or `days=7`, `limit=20`, `action=blocked` |
| GET | `/stats/recent` | `from`/`to` or `hours=24` or `days=7`, `page=1`, `limit=50`, `action`, `domain`, `client_ip` |

## Pagination

List endpoints return:

```json
{ "items": [], "total": 0, "page": 1, "limit": 20 }
```

## Health

| Method | Path | Response |
|--------|------|----------|
| GET | `/health` | `{"status":"ok"}` |
