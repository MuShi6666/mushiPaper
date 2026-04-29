<template>
  <Teleport to="body">
    <div v-if="open" class="dialog-backdrop" @click="closeAuthDialog">
      <section class="auth-dialog" @click.stop>
        <button class="dialog-close" type="button" @click="closeAuthDialog">×</button>

        <div class="section-head">
          <h2>登录或注册</h2>
          <p>登录后即可上传壁纸、编辑头像和名字，并参与社区分享。</p>
        </div>

        <div class="auth-tabs">
          <button class="chip" :class="{ active: localMode === 'login' }" @click="localMode = 'login'">登录</button>
          <button class="chip" :class="{ active: localMode === 'register' }" @click="localMode = 'register'">注册</button>
        </div>

        <form class="form-card auth-dialog-form" @submit.prevent="submit">
          <div v-if="localMode === 'register'" class="field">
            <label for="dialog-username">用户名</label>
            <input id="dialog-username" v-model="registerForm.username" class="search" type="text" required />
          </div>

          <div class="field">
            <label :for="localMode === 'login' ? 'dialog-login' : 'dialog-email'">
              {{ localMode === 'login' ? '邮箱或用户名' : '邮箱' }}
            </label>
            <input
              :id="localMode === 'login' ? 'dialog-login' : 'dialog-email'"
              v-model="accountField"
              class="search"
              :type="localMode === 'login' ? 'text' : 'email'"
              required
            />
          </div>

          <div class="field">
            <label for="dialog-password">密码</label>
            <input id="dialog-password" v-model="passwordField" class="search" type="password" required />
          </div>

          <p v-if="error" class="error-text">{{ error }}</p>

          <button class="primary-action submit-button" type="submit" :disabled="loading">
            {{ loading ? '提交中...' : localMode === 'login' ? '登录' : '注册并登录' }}
          </button>
        </form>
      </section>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useSession } from '@/composables/useSession'
import { closeAuthDialog, useAuthDialog } from '@/composables/useAuthDialog'

const router = useRouter()
const { loading, login, register } = useSession()
const { open, mode } = useAuthDialog()

const localMode = ref<'login' | 'register'>('login')
const error = ref('')
const loginForm = ref({
  login: '',
  password: '',
})
const registerForm = ref({
  username: '',
  email: '',
  password: '',
})

watch(mode, (value) => {
  localMode.value = value
  error.value = ''
}, { immediate: true })

const accountField = computed({
  get: () => (localMode.value === 'login' ? loginForm.value.login : registerForm.value.email),
  set: (value: string) => {
    if (localMode.value === 'login') {
      loginForm.value.login = value
    } else {
      registerForm.value.email = value
    }
  },
})

const passwordField = computed({
  get: () => (localMode.value === 'login' ? loginForm.value.password : registerForm.value.password),
  set: (value: string) => {
    if (localMode.value === 'login') {
      loginForm.value.password = value
    } else {
      registerForm.value.password = value
    }
  },
})

async function submit() {
  error.value = ''
  try {
    if (localMode.value === 'login') {
      await login(loginForm.value)
    } else {
      await register(registerForm.value)
    }
    closeAuthDialog()
    if (router.currentRoute.value.path === '/auth') {
      await router.replace('/community')
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : '提交失败'
  }
}
</script>
