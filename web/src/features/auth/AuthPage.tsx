import { useState, type ChangeEvent, type FormEvent } from 'react'
import { demoLogin, login, register } from '../../api/auth'
import type { AuthResponse } from '../../types'

interface AuthPageProps {
  onLogin: (authData: AuthResponse) => void
  apiUrl: string
}

export function AuthPage({ onLogin, apiUrl }: AuthPageProps) {
  const [isLogin, setIsLogin] = useState(true)
  const [formData, setFormData] = useState({ username: '', email: '', password: '' })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      const data = isLogin
        ? await login(apiUrl, formData.email, formData.password)
        : await register(apiUrl, formData.username, formData.email, formData.password)
      onLogin(data)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Authentication failed')
    } finally {
      setLoading(false)
    }
  }

  const handleDemo = async () => {
    setError('')
    setLoading(true)
    try {
      const data = await demoLogin(apiUrl)
      onLogin(data)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Demo account not available')
    } finally {
      setLoading(false)
    }
  }

  const handleChange = (e: ChangeEvent<HTMLInputElement>) => {
    setFormData((prev) => ({ ...prev, [e.target.name]: e.target.value }))
  }

  return (
    <div className="auth-shell">
      <div className="auth-hero">
        <h1>Book Boy</h1>
        <p>Switch seamlessly between physical books and audiobooks without losing your place.</p>
      </div>

      <div className="card auth-card">
        <h2>{isLogin ? 'Welcome back' : 'Create your shelf'}</h2>

        {error && <div className="error">{error}</div>}

        <form onSubmit={handleSubmit}>
          {!isLogin && (
            <div className="form-group">
              <label>Username</label>
              <input
                type="text"
                name="username"
                value={formData.username}
                onChange={handleChange}
                minLength={3}
                required
              />
            </div>
          )}

          <div className="form-group">
            <label>Email</label>
            <input
              type="email"
              name="email"
              value={formData.email}
              onChange={handleChange}
              required
            />
          </div>

          <div className="form-group">
            <label>Password</label>
            <input
              type="password"
              name="password"
              value={formData.password}
              onChange={handleChange}
              minLength={isLogin ? 1 : 8}
              required
            />
          </div>

          <button type="submit" className="btn btn-primary btn-full" disabled={loading}>
            {loading ? 'Loading...' : isLogin ? 'Sign In' : 'Create Account'}
          </button>
        </form>

        {isLogin && (
          <>
            <div className="auth-divider">
              <span>or explore instantly</span>
            </div>
            <button type="button" onClick={handleDemo} className="btn btn-demo" disabled={loading}>
              {loading ? 'Loading...' : 'Try Demo Account — Pre-synced books & audiobooks'}
            </button>
          </>
        )}

        <p className="auth-switch">
          {isLogin ? "Don't have an account? " : 'Already have an account? '}
          <button type="button" onClick={() => setIsLogin(!isLogin)} className="link-btn">
            {isLogin ? 'Register' : 'Sign In'}
          </button>
        </p>
      </div>
    </div>
  )
}
