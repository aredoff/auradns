import { useEffect, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  DndContext,
  closestCenter,
  KeyboardSensor,
  PointerSensor,
  useSensor,
  useSensors,
  type DragEndEvent,
} from "@dnd-kit/core"
import {
  SortableContext,
  sortableKeyboardCoordinates,
  useSortable,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable"
import { CSS } from "@dnd-kit/utilities"
import { GripVertical, Pencil, Plus, Trash2 } from "lucide-react"
import { toast } from "sonner"
import { api } from "@/lib/api"
import type { Rule } from "@/lib/types"
import { parsePatterns } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { Badge } from "@/components/ui/badge"
import { Switch } from "@/components/ui/switch"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { ConfirmDialog } from "@/components/confirm-dialog"
import { Pagination } from "@/components/pagination"

const PAGE_SIZE = 20

function SortableRule({ rule, onToggle, onEdit, onDelete }: {
  rule: Rule
  onToggle: (id: number, enabled: boolean) => void
  onEdit: (rule: Rule) => void
  onDelete: (rule: Rule) => void
}) {
  const { attributes, listeners, setNodeRef, transform, transition } = useSortable({ id: rule.id })

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
  }

  return (
    <div ref={setNodeRef} style={style} className="flex flex-col gap-3 rounded-lg border p-4 sm:flex-row sm:items-center sm:gap-4">
      <div className="flex items-center gap-2 sm:contents">
        <button className="cursor-grab text-muted-foreground" {...attributes} {...listeners}>
          <GripVertical className="h-5 w-5" />
        </button>
        <span className="w-8 text-sm text-muted-foreground">#{rule.position}</span>
        {rule.name && <span className="text-sm font-medium">{rule.name}</span>}
        <Badge variant={rule.action === "deny" ? "destructive" : "success"}>{rule.action}</Badge>
      </div>
      <div className="flex w-full flex-wrap gap-1 sm:flex-1">
        {rule.patterns.map((p) => (
          <Badge key={p} variant="outline" className="font-mono">{p}</Badge>
        ))}
      </div>
      <div className="flex items-center justify-between sm:justify-end sm:gap-2">
        <div className="flex items-center gap-2">
          <Switch checked={rule.enabled} onCheckedChange={(v) => onToggle(rule.id, v)} />
          <span className="text-sm">Enabled</span>
        </div>
        <div className="flex items-center gap-1">
          <Button size="sm" variant="ghost" onClick={() => onEdit(rule)}>
            <Pencil className="h-4 w-4" />
          </Button>
          <Button size="sm" variant="ghost" onClick={() => onDelete(rule)}>
            <Trash2 className="h-4 w-4" />
          </Button>
        </div>
      </div>
    </div>
  )
}

export function RulesPage() {
  const queryClient = useQueryClient()
  const [newAction, setNewAction] = useState<"allow" | "deny">("deny")
  const [newName, setNewName] = useState("")
  const [newPatterns, setNewPatterns] = useState("")
  const [testDomain, setTestDomain] = useState("")
  const [testResult, setTestResult] = useState("")
  const [editingRule, setEditingRule] = useState<Rule | null>(null)
  const [editAction, setEditAction] = useState<"allow" | "deny">("deny")
  const [editName, setEditName] = useState("")
  const [editPatterns, setEditPatterns] = useState("")
  const [editEnabled, setEditEnabled] = useState(true)
  const [editPosition, setEditPosition] = useState("0")
  const [deletingRule, setDeletingRule] = useState<Rule | null>(null)
  const [page, setPage] = useState(1)

  const { data: rulesPage } = useQuery({
    queryKey: ["rules", page],
    queryFn: () => api.getRules(page, PAGE_SIZE),
  })
  const rules = rulesPage?.items ?? []

  useEffect(() => {
    if (!editingRule) return
    setEditAction(editingRule.action)
    setEditName(editingRule.name)
    setEditPatterns(editingRule.patterns.join("\n"))
    setEditEnabled(editingRule.enabled)
    setEditPosition(String(editingRule.position))
  }, [editingRule])

  const sensors = useSensors(
    useSensor(PointerSensor),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates })
  )

  const createMutation = useMutation({
    mutationFn: () =>
      api.createRule({
        name: newName.trim(),
        action: newAction,
        patterns: parsePatterns(newPatterns),
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["rules"] })
      setNewName("")
      setNewPatterns("")
      toast.success("Rule created")
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const updateMutation = useMutation({
    mutationFn: () => {
      if (!editingRule) throw new Error("no rule selected")
      const position = Number.parseInt(editPosition, 10)
      return api.updateRule(editingRule.id, {
        name: editName.trim(),
        action: editAction,
        patterns: parsePatterns(editPatterns),
        enabled: editEnabled,
        position: Number.isNaN(position) ? editingRule.position : position,
      })
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["rules"] })
      setEditingRule(null)
      toast.success("Rule updated")
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const toggleMutation = useMutation({
    mutationFn: ({ id, enabled }: { id: number; enabled: boolean }) => api.updateRule(id, { enabled }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["rules"] }),
  })

  const moveMutation = useMutation({
    mutationFn: ({ id, position }: { id: number; position: number }) =>
      api.updateRule(id, { position }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["rules"] }),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => api.deleteRule(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["rules"] })
      setDeletingRule(null)
      toast.success("Rule deleted")
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event
    if (!over || active.id === over.id) return
    const activeRule = rules.find((r) => r.id === active.id)
    const overRule = rules.find((r) => r.id === over.id)
    if (!activeRule || !overRule) return
    moveMutation.mutate({ id: activeRule.id, position: overRule.position })
  }

  const handleEvaluate = async (domain: string) => {
    setTestDomain(domain)
    try {
      const result = await api.evaluate(domain)
      setTestResult(`${result.domain} → ${result.action}${result.match ? ` (rule #${result.match.rule_id}, ${result.match.pattern})` : ""}`)
    } catch (err) {
      setTestResult((err as Error).message)
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-bold">Rules</h1>
        <Dialog>
          <DialogTrigger asChild>
            <Button><Plus className="h-4 w-4" /> Add rule</Button>
          </DialogTrigger>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>New rule</DialogTitle>
            </DialogHeader>
            <div className="space-y-4">
              <Input
                placeholder="Name (optional)"
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
              />
              <Select value={newAction} onValueChange={(v) => setNewAction(v as "allow" | "deny")}>
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="allow">Allow</SelectItem>
                  <SelectItem value="deny">Deny</SelectItem>
                </SelectContent>
              </Select>
              <Textarea
                placeholder={"*.tiktok.com\n*ads*\ngoogle.com"}
                value={newPatterns}
                onChange={(e) => setNewPatterns(e.target.value)}
                rows={5}
              />
              <Button onClick={() => createMutation.mutate()} disabled={!newPatterns.trim() || createMutation.isPending}>
                Create
              </Button>
            </div>
          </DialogContent>
        </Dialog>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Test domain</CardTitle>
        </CardHeader>
        <CardContent className="flex flex-col gap-3 sm:flex-row sm:items-center sm:gap-4">
          <Input
            placeholder="example.com"
            value={testDomain}
            onChange={(e) => setTestDomain(e.target.value)}
            className="w-full sm:max-w-sm"
          />
          <Button variant="outline" className="w-full sm:w-auto" onClick={() => handleEvaluate(testDomain)}>Evaluate</Button>
          {testResult && <span className="text-sm break-all">{testResult}</span>}
        </CardContent>
      </Card>

      <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={handleDragEnd}>
        <SortableContext items={rules.map((r) => r.id)} strategy={verticalListSortingStrategy}>
          <div className="space-y-2">
            {rules.map((rule) => (
              <SortableRule
                key={rule.id}
                rule={rule}
                onToggle={(id, enabled) => toggleMutation.mutate({ id, enabled })}
                onEdit={setEditingRule}
                onDelete={setDeletingRule}
              />
            ))}
          </div>
        </SortableContext>
      </DndContext>

      {rulesPage && (
        <Pagination
          page={rulesPage.page}
          total={rulesPage.total}
          limit={rulesPage.limit}
          onPageChange={setPage}
        />
      )}

      <Dialog open={editingRule !== null} onOpenChange={(open) => !open && setEditingRule(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Edit rule #{editingRule?.position}</DialogTitle>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-1">
              <label className="text-sm text-muted-foreground">Name</label>
              <Input
                placeholder="Name (optional)"
                value={editName}
                onChange={(e) => setEditName(e.target.value)}
              />
            </div>
            <Select value={editAction} onValueChange={(v) => setEditAction(v as "allow" | "deny")}>
              <SelectTrigger><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="allow">Allow</SelectItem>
                <SelectItem value="deny">Deny</SelectItem>
              </SelectContent>
            </Select>
            <div className="space-y-1">
              <label className="text-sm text-muted-foreground">Patterns (one per line)</label>
              <Textarea
                value={editPatterns}
                onChange={(e) => setEditPatterns(e.target.value)}
                rows={6}
              />
            </div>
            <div className="space-y-1">
              <label className="text-sm text-muted-foreground">Position (0 = first, lower = higher priority)</label>
              <Input
                type="number"
                min={0}
                value={editPosition}
                onChange={(e) => setEditPosition(e.target.value)}
              />
            </div>
            <div className="flex items-center gap-2">
              <Switch checked={editEnabled} onCheckedChange={setEditEnabled} />
              <span className="text-sm">Enabled</span>
            </div>
            <Button onClick={() => updateMutation.mutate()} disabled={!editPatterns.trim() || updateMutation.isPending}>
              Save
            </Button>
          </div>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={deletingRule !== null}
        title="Delete rule?"
        description={
          deletingRule
            ? `Delete rule #${deletingRule.position}${deletingRule.name ? ` "${deletingRule.name}"` : ""} (${deletingRule.action}) with patterns: ${deletingRule.patterns.join(", ")}?`
            : ""
        }
        confirmLabel="Delete"
        onConfirm={() => deletingRule && deleteMutation.mutate(deletingRule.id)}
        onCancel={() => setDeletingRule(null)}
      />
    </div>
  )
}
