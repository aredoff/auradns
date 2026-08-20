import { formatLocalDateTime } from "@/lib/datetime"

export type PresetTimeRangeId = "1h" | "24h" | "7d" | "30d"
export type TimeRangeId = PresetTimeRangeId | "custom"

export type TimeRange = {
  id: PresetTimeRangeId
  label: string
  hours?: number
  days?: number
}

export const TIME_RANGES: TimeRange[] = [
  { id: "1h", label: "Last hour", hours: 1 },
  { id: "24h", label: "Last 24 hours", hours: 24 },
  { id: "7d", label: "Last 7 days", days: 7 },
  { id: "30d", label: "Last 30 days", days: 30 },
]

export type TimeRangeSelection = {
  preset: TimeRangeId
  from: string
  to: string
}

export type StatsRangeParams = {
  hours?: number
  days?: number
  from?: string
  to?: string
}

export const DEFAULT_TIME_RANGE: TimeRangeSelection = {
  preset: "24h",
  ...defaultCustomRange(),
}

export function getTimeRange(id: PresetTimeRangeId): TimeRange {
  return TIME_RANGES.find((r) => r.id === id) ?? TIME_RANGES[1]
}

export function defaultCustomRange(): { from: string; to: string } {
  const to = new Date()
  const from = new Date(to.getTime() - 24 * 60 * 60 * 1000)
  return { from: toLocalInputValue(from), to: toLocalInputValue(to) }
}

export function toLocalInputValue(date: Date): string {
  const pad = (n: number) => String(n).padStart(2, "0")
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function localInputToISO(value: string): string {
  return new Date(value).toISOString()
}

export function selectionToParams(selection: TimeRangeSelection): StatsRangeParams {
  if (selection.preset === "custom") {
    return {
      from: localInputToISO(selection.from),
      to: localInputToISO(selection.to),
    }
  }
  const range = getTimeRange(selection.preset)
  if (range.hours) return { hours: range.hours }
  return { days: range.days ?? 7 }
}

export function selectionLabel(selection: TimeRangeSelection): string {
  if (selection.preset === "custom") {
    const from = formatLocalDateTime(selection.from)
    const to = formatLocalDateTime(selection.to)
    return `${from} – ${to}`
  }
  return getTimeRange(selection.preset).label.toLowerCase()
}

export function selectionQueryKey(selection: TimeRangeSelection): string {
  return JSON.stringify(selectionToParams(selection))
}
