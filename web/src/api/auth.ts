import type { AuthResponse } from '../types'
import { ApiError } from './client'

async function postAuth(apiUrl: string, path: string, body?: unknown): Promise<AuthResponse> {
  const response = await fetch(`${apiUrl}${path}`, {
    method: 'POST',
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  })

  const data = await response.json().catch(() => null)
  if (!response.ok) {
    throw new ApiError(data?.error || 'Authentication failed', response.status)
  }
  return data as AuthResponse
}

export function login(apiUrl: string, email: string, password: string) {
  return postAuth(apiUrl, '/auth/login', { email, password })
}

export function register(apiUrl: string, username: string, email: string, password: string) {
  return postAuth(apiUrl, '/auth/register', { username, email, password })
}

export function demoLogin(apiUrl: string) {
  return postAuth(apiUrl, '/auth/demo')
}
