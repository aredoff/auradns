import { Input } from "@/components/ui/input"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { TIME_RANGES, type TimeRangeId, type TimeRangeSelection } from "@/lib/time-range"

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
    <div className="flex flex-col items-end gap-2">
      <Tabs value={activeTab} onValueChange={(v) => setPreset(v as TimeRangeId)}>
        <TabsList>
          {TIME_RANGES.map((range) => (
            <TabsTrigger key={range.id} value={range.id}>
              {range.label}
            </TabsTrigger>
          ))}
          <TabsTrigger value="custom">Custom</TabsTrigger>
        </TabsList>
      </Tabs>

      {activeTab === "custom" && (
        <div className="flex flex-wrap items-center gap-2">
          <Input
            type="datetime-local"
            value={value.from}
            onChange={(e) => onChange({ ...value, preset: "custom", from: e.target.value })}
            className="w-52"
          />
          <span className="text-sm text-muted-foreground">to</span>
          <Input
            type="datetime-local"
            value={value.to}
            onChange={(e) => onChange({ ...value, preset: "custom", to: e.target.value })}
            className="w-52"
          />
        </div>
      )}
    </div>
  )
}
