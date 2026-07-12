import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { BrowserRouter, Route, Routes } from "react-router-dom"
import { Toaster } from "sonner"
import { Layout } from "@/components/layout"
import { AuthProvider, ProtectedRoute } from "@/lib/auth"
import { DashboardPage } from "@/pages/dashboard"
import { LoginPage } from "@/pages/login"
import { QueriesPage } from "@/pages/queries"
import { RulesPage } from "@/pages/rules"
import { SettingsPage } from "@/pages/settings"

const queryClient = new QueryClient()

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <AuthProvider>
          <Routes>
            <Route path="/login" element={<LoginPage />} />
            <Route
              path="/*"
              element={
                <ProtectedRoute>
                  <Layout>
                    <Routes>
                      <Route path="/" element={<DashboardPage />} />
                      <Route path="/queries" element={<QueriesPage />} />
                      <Route path="/rules" element={<RulesPage />} />
                      <Route path="/settings" element={<SettingsPage />} />
                    </Routes>
                  </Layout>
                </ProtectedRoute>
              }
            />
          </Routes>
        </AuthProvider>
      </BrowserRouter>
      <Toaster position="top-center" />
    </QueryClientProvider>
  )
}
