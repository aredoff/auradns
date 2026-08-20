import type {
  EvaluateResult,
  Paginated,
  QueryStat,
  Rule,
  Settings,
  StatsSummary,
  TimeSeriesStats,
  TopDomain,
} from "./types"
import type { StatsRangeParams } from "./time-range"

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`/api${path}`, {
    credentials: "include",
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...init?.headers,
    },
  })
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(JSON.stringify(body))
  }
  if (res.status === 204) {
    return undefined as T
  }
  return res.json()
}

function statsParams(range: StatsRangeParams) {
  const params = new URLSearchParams()
  if (range.from) {
    params.set("from", range.from)
    if (range.to) params.set("to", range.to)
    return params
  }
  if (range.hours) params.set("hours", String(range.hours))
  else params.set("days", String(range.days ?? 7))
  return params
}

function pageParams(page: number, limit: number) {
  const params = new URLSearchParams()
  params.set("page", String(page))
  params.set("limit", String(limit))
  return params
}

export type RecentQueryParams = StatsRangeParams & {
  page?: number
  limit?: number
  action?: string
  domain?: string
  client_ip?: string
}

export const api = {
  getSession: () => request<{ authenticated: boolean }>("/auth/session"),
  login: (username: string, password: string) =>
    request<{ authenticated: boolean }>("/login", {
      method: "POST",
      body: JSON.stringify({ username, password }),
    }),
  logout: () => request<void>("/logout", { method: "POST" }),
  getRules: (page = 1, limit = 20) =>
    request<Paginated<Rule>>(`/rules?${pageParams(page, limit)}`),
  createRule: (body: { name?: string; action: string; patterns: string[] }) =>
    request<Rule>("/rules", { method: "POST", body: JSON.stringify(body) }),
  updateRule: (id: number, body: Partial<{ name: string; action: string; patterns: string[]; enabled: boolean; position: number }>) =>
    request<Rule>(`/rules/${id}`, { method: "PATCH", body: JSON.stringify(body) }),
  deleteRule: (id: number) => request<void>(`/rules/${id}`, { method: "DELETE" }),
  reorderRules: (ids: number[]) =>
    request<Rule[]>("/rules/reorder", { method: "PUT", body: JSON.stringify({ ids }) }),
  evaluate: (domain: string) => request<EvaluateResult>(`/evaluate?domain=${encodeURIComponent(domain)}`),
  getSettings: () => request<Settings>("/settings"),
  updateSettings: (body: Settings) =>
    request<Settings>("/settings", { method: "PATCH", body: JSON.stringify(body) }),
  getSummary: (range: StatsRangeParams) =>
    request<StatsSummary>(`/stats/summary?${statsParams(range)}`),
  getTop: (range: StatsRangeParams, action = "", limit = 20) => {
    const params = statsParams(range)
    params.set("limit", String(limit))
    if (action) params.set("action", action)
    return request<TopDomain[]>(`/stats/top?${params}`)
  },
  getRecent: (params: RecentQueryParams) => {
    const query = statsParams(params)
    query.set("page", String(params.page ?? 1))
    query.set("limit", String(params.limit ?? 50))
    if (params.action) query.set("action", params.action)
    if (params.domain) query.set("domain", params.domain)
    if (params.client_ip) query.set("client_ip", params.client_ip)
    return request<Paginated<QueryStat>>(`/stats/recent?${query}`)
  },
  getStats: (range: StatsRangeParams) =>
    request<TimeSeriesStats>(`/stats?${statsParams(range)}`),
}
