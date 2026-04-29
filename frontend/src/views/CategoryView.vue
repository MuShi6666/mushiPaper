<template>
  <section class="stack">
    <div class="section-head">
      <h1># {{ route.params.slug }}</h1>
      <p>按分类浏览壁纸内容。</p>
    </div>

    <StatePanel
      v-if="loading"
      title="正在整理分类内容"
      description="即将展示这个分类下的壁纸。"
    />
    <StatePanel v-else-if="error" tone="error" title="加载失败" :description="error" />
    <StatePanel
      v-else-if="wallpapers.length === 0"
      title="这个分类还没有内容"
      description="后续接入后台上传后，这里会自动丰富起来。"
    />
    <div v-else class="grid">
      <WallpaperCard v-for="wallpaper in wallpapers" :key="wallpaper.id" :wallpaper="wallpaper" />
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { fetchWallpapers } from '@/api/wallpapers'
import StatePanel from '@/components/StatePanel.vue'
import WallpaperCard from '@/components/WallpaperCard.vue'
import type { Wallpaper } from '@/types'

const route = useRoute()
const wallpapers = ref<Wallpaper[]>([])
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const response = await fetchWallpapers({ category: String(route.params.slug) })
    wallpapers.value = response.items
  } catch (err) {
    error.value = err instanceof Error ? err.message : '未知错误'
  } finally {
    loading.value = false
  }
}

watch(() => route.params.slug, load)
onMounted(load)
</script>
