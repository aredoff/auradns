export type RuleAction = "allow" | "deny"

export interface Rule {
  id: number
  name: string
  action: RuleAction
  position: number
  enabled: boolean
  patterns: string[]
  created_at: string
}

export interface Settings {
  default_action: RuleAction
}

export interface StatsSummary {
  blocked: number
  allowed: number
  total: number
}

export interface TopDomain {
  domain: string
  count: number
  action: string
}

export interface QueryStat {
  id: number
  domain: string
  client_ip: string
  action: string
  created_at: string
}

export interface Paginated<T> {
  items: T[]
  total: number
  page: number
  limit: number
}

export interface TimeSeriesPoint {
  time: string
  blocked: number
  allowed: number
  total: number
}

export interface TimeSeriesStats {
  interval: "minute" | "hour" | "day" | "week"
  points: TimeSeriesPoint[]
}

export interface EvaluateResult {
  domain: string
  action: RuleAction
  match?: {
    rule_id: number
    action: RuleAction
    pattern: string
  }
}
