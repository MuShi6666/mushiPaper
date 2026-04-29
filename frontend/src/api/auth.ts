import type { AuthResult, User } from '@/types'
import { request } from './client'

export function register(payload: { username: string; email: string; password: string }) {
  return request<AuthResult>('/auth/register', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function login(payload: { login: string; password: string }) {
  return request<AuthResult>('/auth/login', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function fetchCurrentUser() {
  return request<User>('/auth/me', {
    auth: true,
  })
}

export function updateProfile(payload: FormData) {
  return request<User>('/auth/profile', {
    method: 'POST',
    body: payload,
    auth: true,
  })
}
