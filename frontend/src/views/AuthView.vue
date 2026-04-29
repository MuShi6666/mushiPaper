<template>
  <section class="stack auth-layout">
    <div class="section-head">
      <h1>登录或注册</h1>
      <p>登录后即可上传壁纸到 MinIO，并让所有人都能在社区里看到它。</p>
    </div>

    <div class="auth-tabs">
      <button class="chip" :class="{ active: mode === 'login' }" @click="mode = 'login'">登录</button>
      <button class="chip" :class="{ active: mode === 'register' }" @click="mode = 'register'">注册</button>
    </div>

    <form class="form-card" @submit.prevent="submit">
      <div v-if="mode === 'register'" class="field">
        <label for="username">用户名</label>
        <input id="username" v-model="registerForm.username" class="search" type="text" required />
      </div>

      <div class="field">
        <label :for="mode === 'login' ? 'login' : 'email'">{{ mode === 'login' ? '邮箱或用户名' : '邮箱' }}</label>
        <input
          :id="mode === 'login' ? 'login' : 'email'"
          v-model="accountField"
          class="search"
          :type="mode === 'login' ? 'text' : 'email'"
          required
        />
      </div>

      <div class="field">
        <label for="password">密码</label>
        <input id="password" v-model="passwordField" class="search" type="password" required />
      </div>

      <p v-if="error" class="error-text">{{ error }}</p>

      <button class="primary-action submit-button" type="submit" :disabled="loading">
        {{ loading ? '提交中...' : mode === 'login' ? '登录' : '注册并登录' }}
      </button>
    </form>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useSession } from '@/composables/useSession'

const router = useRouter()
const { loading, login, register } = useSession()
const mode = ref<'login' | 'register'>('login')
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

const accountField = computed({
  get: () => (mode.value === 'login' ? loginForm.value.login : registerForm.value.email),
  set: (value: string) => {
    if (mode.value === 'login') {
      loginForm.value.login = value
    } else {
      registerForm.value.email = value
    }
  },
})

const passwordField = computed({
  get: () => (mode.value === 'login' ? loginForm.value.password : registerForm.value.password),
  set: (value: string) => {
    if (mode.value === 'login') {
      loginForm.value.password = value
    } else {
      registerForm.value.password = value
    }
  },
})

async function submit() {
  error.value = ''
  try {
    if (mode.value === 'login') {
      await login(loginForm.value)
    } else {
      await register(registerForm.value)
    }
    await router.push('/upload')
  } catch (err) {
    error.value = err instanceof Error ? err.message : '提交失败'
  }
}
</script>
