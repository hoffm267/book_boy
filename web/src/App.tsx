import { useEffect, useState } from 'react'
import { AuthProvider } from './features/auth/AuthContext'
import { AuthPage } from './features/auth/AuthPage'
import { Dashboard } from './features/library/Dashboard'
import type { AuthResponse, User } from './types'

const API_URL = import.meta.env.VITE_API_URL || '/api'

function App() {
  const [token, setToken] = useState<string | null>(() => localStorage.getItem('token'))
  const [user, setUser] = useState<User | null>(null)

  useEffect(() => {
    const storedUser = localStorage.getItem('user')
    if (storedUser) {
      try {
        setUser(JSON.parse(storedUser) as User)
      } catch {
        localStorage.removeItem('user')
      }
    }
  }, [])

  const handleLogin = (authData: AuthResponse) => {
    setToken(authData.token)
    setUser(authData.user)
    localStorage.setItem('token', authData.token)
    localStorage.setItem('user', JSON.stringify(authData.user))
  }

  const handleLogout = () => {
    setToken(null)
    setUser(null)
    localStorage.removeItem('token')
    localStorage.removeItem('user')
  }

  return (
    <div className="container">
      {!token || !user ? (
        <AuthPage onLogin={handleLogin} apiUrl={API_URL} />
      ) : (
        <AuthProvider token={token} user={user} apiUrl={API_URL} onLogout={handleLogout}>
          <Dashboard />
        </AuthProvider>
      )}
    </div>
  )
}

export default App
