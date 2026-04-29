<template>
  <section class="stack">
    <section class="landing">
      <div class="section-head">
        <h1>把你的壁纸上传到社区</h1>
        <p>注册账号后即可上传图片、填写名字和分类，提交成功后会自动出现在社区导航下。</p>
      </div>
      <div class="detail-actions">
        <RouterLink class="primary-action" to="/community">进入社区</RouterLink>
        <RouterLink class="secondary-action" to="/upload">开始上传</RouterLink>
      </div>
    </section>

    <div class="section-head">
      <h2>最新社区壁纸</h2>
      <p>最近上传的作品会优先出现在这里。</p>
    </div>

    <StatePanel
      v-if="loading"
      title="正在加载社区壁纸"
      description="我们正在整理最新上传的内容。"
    />
    <StatePanel v-else-if="error" tone="error" title="加载失败" :description="error" />
    <StatePanel
      v-else-if="wallpapers.length === 0"
      title="社区还没有壁纸"
      description="你可以先注册并上传第一张壁纸。"
    />

    <div v-else class="home-wallpaper-grid">
      <HomeWallpaperCard v-for="wallpaper in wallpapers" :key="wallpaper.id" :wallpaper="wallpaper" />
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { fetchWallpapers } from '@/api/wallpapers'
import HomeWallpaperCard from '@/components/HomeWallpaperCard.vue'
import StatePanel from '@/components/StatePanel.vue'
import type { Wallpaper } from '@/types'

const wallpapers = ref<Wallpaper[]>([])
const loading = ref(true)
const error = ref('')

async function loadWallpapers() {
  loading.value = true
  error.value = ''

  try {
    const response = await fetchWallpapers()
    wallpapers.value = response.items.slice(0, 8)
  } catch (err) {
    error.value = err instanceof Error ? err.message : '未知错误'
  } finally {
    loading.value = false
  }
}

onMounted(loadWallpapers)
</script>
