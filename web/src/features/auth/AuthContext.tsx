import { createContext, useContext, useMemo, type ReactNode } from 'react'
import { createApiClient, type ApiClient } from '../../api/client'
import type { User } from '../../types'

interface AuthContextValue {
  token: string
  user: User
  apiUrl: string
  client: ApiClient
  onLogout: () => void
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({
  children,
  token,
  user,
  apiUrl,
  onLogout,
}: {
  children: ReactNode
  token: string
  user: User
  apiUrl: string
  onLogout: () => void
}) {
  const client = useMemo(
    () => createApiClient(apiUrl, token, onLogout),
    [apiUrl, token, onLogout]
  )

  return (
    <AuthContext.Provider value={{ token, user, apiUrl, client, onLogout }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return ctx
}
