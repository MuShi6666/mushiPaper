import type { User } from '@/types'

const TOKEN_KEY = 'mushiPaper_token'
const USER_KEY = 'mushiPaper_user'

export function getStoredToken() {
  if (typeof window === 'undefined') {
    return ''
  }
  return window.localStorage.getItem(TOKEN_KEY) ?? ''
}

export function setStoredToken(token: string) {
  if (typeof window === 'undefined') {
    return
  }
  window.localStorage.setItem(TOKEN_KEY, token)
}

export function getStoredUser() {
  if (typeof window === 'undefined') {
    return null
  }

  const raw = window.localStorage.getItem(USER_KEY)
  if (!raw) {
    return null
  }

  try {
    return normalizeUser(JSON.parse(raw) as Partial<User>)
  } catch {
    return null
  }
}

export function setStoredUser(user: User) {
  if (typeof window === 'undefined') {
    return
  }
  window.localStorage.setItem(USER_KEY, JSON.stringify(normalizeUser(user)))
}

export function clearStoredSession() {
  if (typeof window === 'undefined') {
    return
  }
  window.localStorage.removeItem(TOKEN_KEY)
  window.localStorage.removeItem(USER_KEY)
}

function normalizeUser(user: Partial<User>): User {
  return {
    id: user.id ?? '',
    username: user.username ?? '',
    display_name: user.display_name ?? user.username ?? '用户',
    email: user.email ?? '',
    avatar_url: user.avatar_url ?? '',
    created_at: user.created_at ?? '',
    updated_at: user.updated_at ?? '',
  }
}
