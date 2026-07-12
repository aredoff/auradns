import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"
import { api } from "@/lib/api"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"

export function SettingsPage() {
  const queryClient = useQueryClient()
  const { data: settings } = useQuery({ queryKey: ["settings"], queryFn: api.getSettings })

  const updateMutation = useMutation({
    mutationFn: (default_action: "allow" | "deny") => api.updateSettings({ default_action }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["settings"] })
      toast.success("Settings saved")
    },
    onError: (err: Error) => toast.error(err.message),
  })

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">Settings</h1>

      <Card>
        <CardHeader>
          <CardTitle>Default action</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <p className="text-sm text-muted-foreground">
            Applied when no rule matches. Use &quot;deny&quot; for block-all + exceptions mode.
          </p>
          <Select
            value={settings?.default_action ?? "deny"}
            onValueChange={(v) => updateMutation.mutate(v as "allow" | "deny")}
          >
            <SelectTrigger className="w-full sm:w-48">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="deny">Deny (block by default)</SelectItem>
              <SelectItem value="allow">Allow (permit by default)</SelectItem>
            </SelectContent>
          </Select>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Upstream DNS</CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-sm text-muted-foreground">
            Configured via environment variables UPSTREAM_1 and UPSTREAM_2 (default: 1.1.1.1, 8.8.8.8).
          </p>
        </CardContent>
      </Card>
    </div>
  )
}
