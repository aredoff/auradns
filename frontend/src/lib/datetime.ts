import type { TimeSeriesStats } from "@/lib/types"

export function formatLocalDateTime(value: string | Date): string {
  const date = typeof value === "string" ? new Date(value) : value
  return date.toLocaleString()
}

export function formatChartLabel(isoUtc: string, interval: TimeSeriesStats["interval"]): string {
  const date = new Date(isoUtc)
  if (interval === "minute" || interval === "hour") {
    return date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
  }
  return date.toLocaleDateString([], { day: "numeric", month: "short" })
}

export function formatChartTooltip(isoUtc: string): string {
  return new Date(isoUtc).toLocaleString()
}
