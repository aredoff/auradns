import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from "react"
import { useLocation, useNavigate } from "react-router-dom"
import { api } from "@/lib/api"

type AuthContextValue = {
  authenticated: boolean
  loading: boolean
  login: (username: string, password: string) => Promise<void>
  logout: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [authenticated, setAuthenticated] = useState(false)
  const [loading, setLoading] = useState(true)
  const navigate = useNavigate()
  const location = useLocation()

  const checkSession = useCallback(async () => {
    try {
      await api.getSession()
      setAuthenticated(true)
    } catch {
      setAuthenticated(false)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void checkSession()
  }, [checkSession])

  useEffect(() => {
    if (loading) return
    if (!authenticated && location.pathname !== "/login") {
      navigate("/login", { replace: true })
    }
    if (authenticated && location.pathname === "/login") {
      navigate("/", { replace: true })
    }
  }, [authenticated, loading, location.pathname, navigate])

  const login = async (username: string, password: string) => {
    await api.login(username, password)
    setAuthenticated(true)
    navigate("/", { replace: true })
  }

  const logout = async () => {
    await api.logout()
    setAuthenticated(false)
    navigate("/login", { replace: true })
  }

  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <span className="text-muted-foreground">Loading...</span>
      </div>
    )
  }

  if (!authenticated && location.pathname !== "/login") {
    return null
  }

  return (
    <AuthContext.Provider value={{ authenticated, loading, login, logout }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error("useAuth must be used within AuthProvider")
  }
  return ctx
}

export function ProtectedRoute({ children }: { children: ReactNode }) {
  const { authenticated } = useAuth()
  if (!authenticated) return null
  return <>{children}</>
}
