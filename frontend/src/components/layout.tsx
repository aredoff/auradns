import { Link, useLocation } from "react-router-dom"
import { BarChart3, List, LogOut, Settings, Shield } from "lucide-react"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"
import { useAuth } from "@/lib/auth"

const nav = [
  { to: "/", label: "Dashboard", icon: BarChart3 },
  { to: "/queries", label: "Queries", icon: List },
  { to: "/rules", label: "Rules", icon: Shield },
  { to: "/settings", label: "Settings", icon: Settings },
]

function NavLink({ item, active, variant }: {
  item: (typeof nav)[number]
  active: boolean
  variant: "header" | "bottom"
}) {
  const Icon = item.icon
  if (variant === "bottom") {
    return (
      <Link
        to={item.to}
        className={cn(
          "flex flex-1 flex-col items-center gap-1 px-2 py-2 text-xs font-medium transition-colors",
          active ? "text-primary" : "text-muted-foreground"
        )}
      >
        <Icon className="h-5 w-5" />
        {item.label}
      </Link>
    )
  }
  return (
    <Link
      to={item.to}
      className={cn(
        "flex items-center gap-2 rounded-md px-3 py-2 text-sm font-medium transition-colors",
        active ? "bg-primary text-primary-foreground" : "text-muted-foreground hover:bg-accent hover:text-foreground"
      )}
    >
      <Icon className="h-4 w-4" />
      {item.label}
    </Link>
  )
}

export function Layout({ children }: { children: React.ReactNode }) {
  const location = useLocation()
  const { logout } = useAuth()

  return (
    <div className="min-h-screen bg-background">
      <header className="border-b">
        <div className="mx-auto flex max-w-7xl items-center justify-between px-4 py-4">
          <div className="flex items-center gap-2">
            <Shield className="h-6 w-6" />
            <span className="text-xl font-bold">AuraDNS</span>
          </div>

          <div className="hidden items-center gap-2 md:flex">
            <nav className="flex gap-1">
              {nav.map((item) => (
                <NavLink
                  key={item.to}
                  item={item}
                  active={location.pathname === item.to}
                  variant="header"
                />
              ))}
            </nav>
            <Button variant="ghost" size="sm" onClick={() => void logout()}>
              <LogOut className="h-4 w-4" />
              Logout
            </Button>
          </div>

          <Button variant="ghost" size="icon" className="md:hidden" onClick={() => void logout()}>
            <LogOut className="h-4 w-4" />
          </Button>
        </div>
      </header>

      <main className="mx-auto max-w-7xl px-4 py-6 pb-20 md:pb-6">{children}</main>

      <nav className="fixed inset-x-0 bottom-0 z-50 flex border-t bg-background pb-[env(safe-area-inset-bottom)] md:hidden">
        {nav.map((item) => (
          <NavLink
            key={item.to}
            item={item}
            active={location.pathname === item.to}
            variant="bottom"
          />
        ))}
      </nav>
    </div>
  )
}
