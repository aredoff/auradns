import { Input } from "@/components/ui/input"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { TIME_RANGES, type TimeRangeId, type TimeRangeSelection } from "@/lib/time-range"

const SHORT_LABELS: Record<string, string> = {
  "1h": "1h",
  "24h": "24h",
  "7d": "7d",
  "30d": "30d",
}

type TimeRangeSelectorProps = {
  value: TimeRangeSelection
  onChange: (value: TimeRangeSelection) => void
}

export function TimeRangeSelector({ value, onChange }: TimeRangeSelectorProps) {
  const activeTab = value.preset

  const setPreset = (preset: TimeRangeId) => {
    onChange({ ...value, preset })
  }

  return (
    <div className="flex w-full flex-col items-stretch gap-2 sm:w-auto sm:items-end">
      <div className="max-w-full overflow-x-auto">
        <Tabs value={activeTab} onValueChange={(v) => setPreset(v as TimeRangeId)}>
          <TabsList>
            {TIME_RANGES.map((range) => (
              <TabsTrigger key={range.id} value={range.id}>
                <span className="sm:hidden">{SHORT_LABELS[range.id]}</span>
                <span className="hidden sm:inline">{range.label}</span>
              </TabsTrigger>
            ))}
            <TabsTrigger value="custom">Custom</TabsTrigger>
          </TabsList>
        </Tabs>
      </div>

      {activeTab === "custom" && (
        <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:items-center">
          <Input
            type="datetime-local"
            value={value.from}
            onChange={(e) => onChange({ ...value, preset: "custom", from: e.target.value })}
            className="w-full sm:w-52"
          />
          <span className="text-sm text-muted-foreground">to</span>
          <Input
            type="datetime-local"
            value={value.to}
            onChange={(e) => onChange({ ...value, preset: "custom", to: e.target.value })}
            className="w-full sm:w-52"
          />
        </div>
      )}
    </div>
  )
}
