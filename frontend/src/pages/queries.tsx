import { useEffect, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { api } from "@/lib/api"
import { formatLocalDateTime } from "@/lib/datetime"
import {
  DEFAULT_TIME_RANGE,
  selectionLabel,
  selectionQueryKey,
  selectionToParams,
  type TimeRangeSelection,
} from "@/lib/time-range"
import { TimeRangeSelector } from "@/components/time-range-selector"
import { Pagination } from "@/components/pagination"
import { Input } from "@/components/ui/input"
import { Badge } from "@/components/ui/badge"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"

const PAGE_SIZE = 50

export function QueriesPage() {
  const [timeRange, setTimeRange] = useState<TimeRangeSelection>(DEFAULT_TIME_RANGE)
  const [action, setAction] = useState("")
  const [domain, setDomain] = useState("")
  const [clientIp, setClientIp] = useState("")
  const [page, setPage] = useState(1)

  const apiRange = selectionToParams(timeRange)
  const rangeKey = selectionQueryKey(timeRange)
  const rangeLabel = selectionLabel(timeRange)

  useEffect(() => {
    setPage(1)
  }, [rangeKey, action, domain, clientIp])

  const { data, isLoading } = useQuery({
    queryKey: ["recent", rangeKey, action, domain, clientIp, page],
    queryFn: () =>
      api.getRecent({
        ...apiRange,
        page,
        limit: PAGE_SIZE,
        action: action || undefined,
        domain: domain || undefined,
        client_ip: clientIp || undefined,
      }),
  })

  const queries = data?.items ?? []

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-bold">DNS Queries</h1>
        <TimeRangeSelector value={timeRange} onChange={setTimeRange} />
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Recent queries ({rangeLabel})</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex flex-wrap items-center gap-4">
            <Input
              placeholder="Filter domain..."
              value={domain}
              onChange={(e) => setDomain(e.target.value)}
              className="w-full sm:w-48"
            />
            <Input
              placeholder="Filter client IP..."
              value={clientIp}
              onChange={(e) => setClientIp(e.target.value)}
              className="w-full sm:w-48"
            />
            <div className="max-w-full overflow-x-auto">
              <Tabs value={action || "all"} onValueChange={(v) => setAction(v === "all" ? "" : v)}>
                <TabsList>
                  <TabsTrigger value="all">All</TabsTrigger>
                  <TabsTrigger value="blocked">Blocked</TabsTrigger>
                  <TabsTrigger value="allowed">Allowed</TabsTrigger>
                </TabsList>
              </Tabs>
            </div>
          </div>

          {isLoading ? (
            <p className="text-muted-foreground">Loading...</p>
          ) : (
            <>
              <div className="space-y-2 sm:hidden">
                {queries.map((q) => (
                  <div key={q.id} className="space-y-1 rounded-lg border p-3">
                    <div className="break-all font-mono text-sm">{q.domain}</div>
                    <div className="flex items-center justify-between text-xs text-muted-foreground">
                      <span>{formatLocalDateTime(q.created_at)}</span>
                      <Badge variant={q.action === "blocked" ? "destructive" : "secondary"}>
                        {q.action}
                      </Badge>
                    </div>
                    <div className="text-xs">{q.client_ip}</div>
                  </div>
                ))}
              </div>

              <div className="hidden sm:block">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Time</TableHead>
                      <TableHead>Domain</TableHead>
                      <TableHead>Client IP</TableHead>
                      <TableHead>Action</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {queries.map((q) => (
                      <TableRow key={q.id}>
                        <TableCell className="text-muted-foreground">
                          {formatLocalDateTime(q.created_at)}
                        </TableCell>
                        <TableCell className="font-mono">{q.domain}</TableCell>
                        <TableCell>{q.client_ip}</TableCell>
                        <TableCell>
                          <Badge variant={q.action === "blocked" ? "destructive" : "secondary"}>
                            {q.action}
                          </Badge>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            </>
          )}

          {data && (
            <Pagination
              page={data.page}
              total={data.total}
              limit={data.limit}
              onPageChange={setPage}
            />
          )}
        </CardContent>
      </Card>
    </div>
  )
}
