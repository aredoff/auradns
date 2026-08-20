import { useState } from "react"
import { Shield } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { formatLocalDateTime } from "@/lib/datetime"
import { useAuth } from "@/lib/auth"

type LoginError = {
  message: string
  attemptsLeft?: number
  lockedUntil?: string
}

function parseLoginError(err: unknown): LoginError {
  if (err instanceof Error) {
    try {
      const data = JSON.parse(err.message) as {
        error?: string
        attempts_left?: number
        locked_until?: string
      }
      if (data.locked_until) {
        const until = formatLocalDateTime(data.locked_until)
        return { message: `IP blocked until ${until}`, lockedUntil: data.locked_until }
      }
      if (data.attempts_left !== undefined) {
        return {
          message: "Invalid username or password",
          attemptsLeft: data.attempts_left,
        }
      }
      return { message: data.error || "Login failed" }
    } catch {
      return { message: err.message }
    }
  }
  return { message: "Login failed" }
}

export function LoginPage() {
  const { login } = useAuth()
  const [username, setUsername] = useState("")
  const [password, setPassword] = useState("")
  const [error, setError] = useState<LoginError | null>(null)
  const [submitting, setSubmitting] = useState(false)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setSubmitting(true)
    setError(null)
    try {
      await login(username, password)
    } catch (err) {
      setError(parseLoginError(err))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-background px-4">
      <Card className="w-full max-w-sm">
        <CardHeader className="text-center">
          <div className="mx-auto mb-2 flex h-12 w-12 items-center justify-center rounded-full bg-primary/10">
            <Shield className="h-6 w-6 text-primary" />
          </div>
          <CardTitle>AuraDNS</CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-4">
            <Input
              placeholder="Username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              autoComplete="username"
              required
            />
            <Input
              type="password"
              placeholder="Password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete="current-password"
              required
            />
            {error && (
              <div className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">
                <p>{error.message}</p>
                {error.attemptsLeft !== undefined && (
                  <p className="mt-1 text-xs">Attempts left: {error.attemptsLeft}</p>
                )}
              </div>
            )}
            <Button type="submit" className="w-full" disabled={submitting}>
              {submitting ? "Signing in..." : "Sign in"}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  )
}
