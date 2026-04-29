import { computed, ref } from 'vue'

type AuthMode = 'login' | 'register'

const open = ref(false)
const mode = ref<AuthMode>('login')

export function openAuthDialog(nextMode: AuthMode = 'login') {
  mode.value = nextMode
  open.value = true
}

export function closeAuthDialog() {
  open.value = false
}

export function useAuthDialog() {
  return {
    open: computed(() => open.value),
    mode: computed(() => mode.value),
    openAuthDialog,
    closeAuthDialog,
  }
}
