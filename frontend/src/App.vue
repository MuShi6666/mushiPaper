<template>
  <div class="app-shell">
    <header class="hero">
      <div class="brand-stack">
        <RouterLink class="brand" to="/">mushiPaper</RouterLink>
        <p class="tagline">让用户上传自己的壁纸，并在社区里被所有人看见</p>
      </div>
      <nav class="nav-pill">
        <div class="nav-wrap">
          <RouterLink to="/">首页</RouterLink>
          <RouterLink to="/community">社区</RouterLink>
          <RouterLink to="/upload">上传</RouterLink>
        </div>
      </nav>
      <div class="session-bar">
        <RouterLink v-if="user" class="session-profile" to="/community">
          <img v-if="user.avatar_url" :src="user.avatar_url" :alt="displayName" class="session-avatar" />
          <span v-else class="session-avatar session-avatar-fallback">{{ displayInitial }}</span>
          <span class="session-name">{{ displayName }}</span>
        </RouterLink>
        <button v-else class="login-square" type="button" @click="openAuthDialog('login')">登录</button>
        <button v-if="user" class="ghost-button" @click="handleLogout">退出</button>
      </div>
    </header>
    <main class="page">
      <RouterView />
    </main>
    <AuthDialog />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { RouterLink, RouterView, useRouter } from 'vue-router'
import AuthDialog from '@/components/AuthDialog.vue'
import { openAuthDialog } from '@/composables/useAuthDialog'
import { useSession } from '@/composables/useSession'

const router = useRouter()
const { user, hydrateSession, logout } = useSession()
const displayName = computed(() => user.value?.display_name || user.value?.username || '用户')
const displayInitial = computed(() => displayName.value.slice(0, 1))

onMounted(() => {
  void hydrateSession()
})

function handleLogout() {
  logout()
  void router.push('/community')
}
</script>
