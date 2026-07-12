import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts"
import { api } from "@/lib/api"
import {
  DEFAULT_TIME_RANGE,
  selectionLabel,
  selectionQueryKey,
  selectionToParams,
  type TimeRangeSelection,
} from "@/lib/time-range"
import { TimeRangeSelector } from "@/components/time-range-selector"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import type { TimeSeriesStats, TopDomain } from "@/lib/types"

const intervalLabels: Record<TimeSeriesStats["interval"], string> = {
  minute: "Queries per minute",
  hour: "Queries per hour",
  day: "Queries per day",
  week: "Queries per week",
}

function parseBucketTime(time: string): Date {
  if (time.includes(" ")) {
    return new Date(time.replace(" ", "T"))
  }
  return new Date(`${time}T00:00:00`)
}

function formatChartLabel(time: string, interval: TimeSeriesStats["interval"]): string {
  const date = parseBucketTime(time)
  if (interval === "minute" || interval === "hour") {
    return date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
  }
  return date.toLocaleDateString([], { day: "numeric", month: "short" })
}

function TopDomainsTable({ title, items }: { title: string; items: TopDomain[] }) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>{title}</CardTitle>
      </CardHeader>
      <CardContent>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Domain</TableHead>
              <TableHead>Count</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {items.map((item) => (
              <TableRow key={item.domain}>
                <TableCell className="max-w-0 break-all font-mono">{item.domain}</TableCell>
                <TableCell>{item.count}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </CardContent>
    </Card>
  )
}

export function DashboardPage() {
  const [timeRange, setTimeRange] = useState<TimeRangeSelection>(DEFAULT_TIME_RANGE)
  const apiRange = selectionToParams(timeRange)
  const rangeKey = selectionQueryKey(timeRange)
  const rangeLabel = selectionLabel(timeRange)

  const { data: summary } = useQuery({
    queryKey: ["summary", rangeKey],
    queryFn: () => api.getSummary(apiRange),
  })
  const { data: series } = useQuery({
    queryKey: ["stats", rangeKey],
    queryFn: () => api.getStats(apiRange),
  })
  const { data: topBlocked } = useQuery({
    queryKey: ["top-blocked", rangeKey],
    queryFn: () => api.getTop(apiRange, "blocked", 10),
  })
  const { data: topAllowed } = useQuery({
    queryKey: ["top-allowed", rangeKey],
    queryFn: () => api.getTop(apiRange, "allowed", 10),
  })

  const interval = series?.interval ?? "day"
  const chartData = (series?.points ?? []).map((point) => ({
    label: formatChartLabel(point.time, interval),
    blocked: point.blocked,
    allowed: point.allowed,
  }))

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-bold">Dashboard</h1>
        <TimeRangeSelector value={timeRange} onChange={setTimeRange} />
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        <Card>
          <CardHeader>
            <CardTitle className="text-sm text-muted-foreground">Blocked ({rangeLabel})</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-3xl font-bold text-destructive">{summary?.blocked ?? 0}</p>
          </CardContent>
        </Card>
        <Card>
          <CardHeader>
            <CardTitle className="text-sm text-muted-foreground">Allowed ({rangeLabel})</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-3xl font-bold text-green-600">{summary?.allowed ?? 0}</p>
          </CardContent>
        </Card>
        <Card>
          <CardHeader>
            <CardTitle className="text-sm text-muted-foreground">Total ({rangeLabel})</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-3xl font-bold">{summary?.total ?? 0}</p>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>{intervalLabels[interval]}</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="h-48 sm:h-64">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={chartData}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="label" angle={-30} textAnchor="end" height={50} tick={{ fontSize: 10 }} />
                <YAxis />
                <Tooltip />
                <Bar dataKey="blocked" fill="#ef4444" name="Blocked" />
                <Bar dataKey="allowed" fill="#22c55e" name="Allowed" />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </CardContent>
      </Card>

      <div className="grid gap-4 md:grid-cols-2">
        <TopDomainsTable title="Top blocked domains" items={topBlocked ?? []} />
        <TopDomainsTable title="Top allowed domains" items={topAllowed ?? []} />
      </div>
    </div>
  )
}
