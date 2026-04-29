<template>
  <section class="community-shell">
    <aside class="community-sidebar-left">
      <div v-if="user" class="community-profile-card">
        <div class="community-profile-cover"></div>
        <div class="community-profile-main">
          <label class="avatar-upload" for="avatar-upload">
            <UserAvatar :src="user.avatar_url" :name="user.display_name" size="lg" />
            <span>更换头像</span>
          </label>
          <input id="avatar-upload" class="sr-only" type="file" accept="image/*" @change="handleAvatarChange" />

          <div class="section-head compact">
            <h2>{{ user.display_name }}</h2>
            <p>@{{ user.username }}</p>
          </div>

          <div class="community-stats">
            <div>
              <strong>{{ myUploads }}</strong>
              <span>发布</span>
            </div>
            <div>
              <strong>{{ myCategories }}</strong>
              <span>分类</span>
            </div>
            <div>
              <strong>{{ totalWallpapers }}</strong>
              <span>社区内容</span>
            </div>
          </div>

          <form class="profile-edit-form" @submit.prevent="saveProfile">
            <input v-model="displayName" class="search" type="text" placeholder="修改公开名字" />
            <button class="primary-action submit-button" type="submit" :disabled="savingProfile">
              {{ savingProfile ? '保存中...' : '保存资料' }}
            </button>
          </form>
          <p v-if="profileMessage" class="success-text">{{ profileMessage }}</p>
          <p v-if="profileError" class="error-text">{{ profileError }}</p>
        </div>
      </div>

      <div v-else class="community-profile-card">
        <div class="community-profile-cover anonymous"></div>
        <div class="community-profile-main">
          <div class="section-head compact">
            <h2>登录后可编辑头像和名字</h2>
            <p>你的公开资料会展示在社区和壁纸卡片里。</p>
          </div>
          <button class="primary-action inline-action" type="button" @click="openAuthDialog()">去登录 / 注册</button>
        </div>
      </div>

      <div class="community-note-card">
        <h3>社区提示</h3>
        <p>上传时写上更清晰的名字和分类，会更容易被别人搜索到。</p>
      </div>
    </aside>

    <div class="community-main">
      <section class="community-stage">
        <div class="community-stage-copy">
          <p class="eyebrow">壁纸社区</p>
          <h1>像作品墙一样浏览所有分享</h1>
          <p>用更强图片感的瀑布布局，快速发现不同风格的社区壁纸。</p>
        </div>
        <div class="community-stage-strip">
          <img
            v-for="wallpaper in previewWallpapers"
            :key="wallpaper.id"
            :src="wallpaper.thumbnail_url"
            :alt="wallpaper.title"
          />
        </div>
      </section>

      <div class="community-toolbar">
        <div class="chips">
          <button class="chip" :class="{ active: selectedCategory === '' }" @click="applyCategory('')">全部</button>
          <button
            v-for="category in categories"
            :key="category"
            class="chip"
            :class="{ active: selectedCategory === category }"
            @click="applyCategory(category)"
          >
            {{ category }}
          </button>
        </div>
        <input v-model="keyword" class="search community-search" type="search" placeholder="搜索名称、描述或分享者" />
      </div>

      <StatePanel
        v-if="loading"
        title="社区内容加载中"
        description="正在获取最新上传的壁纸。"
      />
      <StatePanel v-else-if="error" tone="error" title="加载失败" :description="error" />
      <StatePanel
        v-else-if="wallpapers.length === 0"
        title="社区还没有匹配内容"
        description="你可以先上传第一张壁纸，或者换个关键词试试。"
      />

      <div v-else class="community-masonry">
        <WallpaperCard v-for="wallpaper in wallpapers" :key="wallpaper.id" :wallpaper="wallpaper" />
      </div>
    </div>

    <aside class="community-sidebar-right">
      <div class="community-panel">
        <h3>最近分享者</h3>
        <div class="contributor-list">
          <div v-for="contributor in topContributors" :key="contributor.name" class="contributor-item">
            <UserAvatar :src="contributor.avatar" :name="contributor.name" size="sm" />
            <div>
              <strong>{{ contributor.name }}</strong>
              <span>{{ contributor.count }} 次分享</span>
            </div>
          </div>
        </div>
      </div>

      <div class="community-panel">
        <h3>热门分类</h3>
        <div class="hot-tag-list">
          <span v-for="entry in hotCategories" :key="entry.name" class="tag">{{ entry.name }} · {{ entry.count }}</span>
        </div>
      </div>
    </aside>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { fetchCategories, fetchWallpapers } from '@/api/wallpapers'
import { openAuthDialog } from '@/composables/useAuthDialog'
import { useSession } from '@/composables/useSession'
import StatePanel from '@/components/StatePanel.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import WallpaperCard from '@/components/WallpaperCard.vue'
import type { Wallpaper } from '@/types'

const route = useRoute()
const router = useRouter()
const { user, updateProfile, hydrateSession } = useSession()

const wallpapers = ref<Wallpaper[]>([])
const categories = ref<string[]>([])
const loading = ref(true)
const error = ref('')
const keyword = ref(typeof route.query.keyword === 'string' ? route.query.keyword : '')
const selectedCategory = ref(typeof route.query.category === 'string' ? route.query.category : '')
const displayName = ref('')
const avatarFile = ref<File | null>(null)
const savingProfile = ref(false)
const profileMessage = ref('')
const profileError = ref('')

const querySignature = computed(() => `${keyword.value}|${selectedCategory.value}`)
const previewWallpapers = computed(() => wallpapers.value.slice(0, 4))
const totalWallpapers = computed(() => wallpapers.value.length)
const myUploads = computed(() => wallpapers.value.filter((item) => item.uploader_name === (user.value?.display_name ?? '')).length)
const myCategories = computed(() => new Set(wallpapers.value.filter((item) => item.uploader_name === (user.value?.display_name ?? '')).map((item) => item.category)).size)
const topContributors = computed(() => {
  const bucket = new Map<string, { name: string; count: number; avatar: string }>()
  for (const item of wallpapers.value) {
    const current = bucket.get(item.uploader_name)
    if (current) {
      current.count += 1
    } else {
      bucket.set(item.uploader_name, {
        name: item.uploader_name,
        count: 1,
        avatar: item.uploader_avatar_url,
      })
    }
  }
  return Array.from(bucket.values()).sort((a, b) => b.count - a.count).slice(0, 6)
})
const hotCategories = computed(() => {
  const bucket = new Map<string, number>()
  for (const item of wallpapers.value) {
    bucket.set(item.category, (bucket.get(item.category) ?? 0) + 1)
  }
  return Array.from(bucket.entries())
    .map(([name, count]) => ({ name, count }))
    .sort((a, b) => b.count - a.count)
    .slice(0, 8)
})

watch(user, (currentUser) => {
  displayName.value = currentUser?.display_name ?? ''
}, { immediate: true })

async function loadCategories() {
  const response = await fetchCategories()
  categories.value = response.items
}

async function loadWallpapers() {
  loading.value = true
  error.value = ''

  try {
    const response = await fetchWallpapers({
      keyword: keyword.value.trim() || undefined,
      category: selectedCategory.value || undefined,
    })
    wallpapers.value = response.items
  } catch (err) {
    error.value = err instanceof Error ? err.message : '未知错误'
  } finally {
    loading.value = false
  }
}

function applyCategory(category: string) {
  selectedCategory.value = category
}

function handleAvatarChange(event: Event) {
  const target = event.target as HTMLInputElement
  avatarFile.value = target.files?.[0] ?? null
}

async function saveProfile() {
  profileError.value = ''
  profileMessage.value = ''

  const payload = new FormData()
  payload.set('display_name', displayName.value)
  if (avatarFile.value) {
    payload.set('avatar', avatarFile.value)
  }

  savingProfile.value = true
  try {
    await updateProfile(payload)
    profileMessage.value = '资料已更新。'
    avatarFile.value = null
  } catch (err) {
    profileError.value = err instanceof Error ? err.message : '资料保存失败'
  } finally {
    savingProfile.value = false
  }
}

watch(querySignature, async () => {
  await router.replace({
    path: '/community',
    query: {
      keyword: keyword.value || undefined,
      category: selectedCategory.value || undefined,
    },
  })
  await loadWallpapers()
})

onMounted(async () => {
  await hydrateSession()
  await loadCategories()
  await loadWallpapers()
})
</script>
