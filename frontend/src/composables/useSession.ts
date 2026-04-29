import { computed, ref } from 'vue'
import { fetchCurrentUser, login as loginRequest, register as registerRequest, updateProfile as updateProfileRequest } from '@/api/auth'
import type { User } from '@/types'
import { clearStoredSession, getStoredToken, getStoredUser, setStoredToken, setStoredUser } from '@/utils/auth'

const token = ref(getStoredToken())
const user = ref<User | null>(getStoredUser())
const loading = ref(false)
const ready = ref(false)

async function hydrateSession() {
  if (ready.value) {
    return
  }

  if (!token.value) {
    ready.value = true
    return
  }

  loading.value = true
  try {
    const currentUser = await fetchCurrentUser()
    user.value = currentUser
    setStoredUser(currentUser)
  } catch {
    clearStoredSession()
    token.value = ''
    user.value = null
  } finally {
    loading.value = false
    ready.value = true
  }
}

async function register(payload: { username: string; email: string; password: string }) {
  loading.value = true
  try {
    const result = await registerRequest(payload)
    token.value = result.token
    user.value = result.user
    setStoredToken(result.token)
    setStoredUser(result.user)
    return result.user
  } finally {
    loading.value = false
    ready.value = true
  }
}

async function login(payload: { login: string; password: string }) {
  loading.value = true
  try {
    const result = await loginRequest(payload)
    token.value = result.token
    user.value = result.user
    setStoredToken(result.token)
    setStoredUser(result.user)
    return result.user
  } finally {
    loading.value = false
    ready.value = true
  }
}

async function refreshProfile() {
  if (!token.value) {
    return null
  }

  const currentUser = await fetchCurrentUser()
  user.value = currentUser
  setStoredUser(currentUser)
  return currentUser
}

async function updateProfile(payload: FormData) {
  loading.value = true
  try {
    const updatedUser = await updateProfileRequest(payload)
    user.value = updatedUser
    setStoredUser(updatedUser)
    return updatedUser
  } finally {
    loading.value = false
    ready.value = true
  }
}

function logout() {
  clearStoredSession()
  token.value = ''
  user.value = null
  ready.value = true
}

export function useSession() {
  return {
    token: computed(() => token.value),
    user: computed(() => user.value),
    isAuthenticated: computed(() => Boolean(token.value && user.value)),
    loading: computed(() => loading.value),
    ready: computed(() => ready.value),
    hydrateSession,
    register,
    login,
    refreshProfile,
    updateProfile,
    logout,
  }
}
