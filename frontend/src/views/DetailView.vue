<template>
  <section class="stack detail-page">
    <StatePanel
      v-if="loading"
      title="正在加载壁纸详情"
      description="即将展示大图预览和详细信息。"
    />
    <StatePanel v-else-if="error" tone="error" title="加载失败" :description="error" />

    <template v-else-if="wallpaper">
      <section class="detail-hero" :style="heroStyle">
        <div class="detail-preview-card">
          <img class="detail-preview-image" :src="wallpaper.image_url" :alt="wallpaper.title" />
        </div>

        <aside class="detail-side-column">
          <div class="detail-info-card">
            <div class="detail-info-grid">
              <span>分类：{{ wallpaper.category }}</span>
              <span>分辨率：{{ wallpaper.width }}×{{ wallpaper.height }}</span>
              <span>格式：{{ wallpaper.format.toUpperCase() }}</span>
              <span>大小：{{ formatFileSize(wallpaper.file_size) }}</span>
              <span>上传者：{{ wallpaper.uploader_name }}</span>
              <span>上传时间：{{ formatDate(wallpaper.created_at) }}</span>
            </div>
          </div>

          <div class="detail-author-card">
            <UserAvatar :src="wallpaper.uploader_avatar_url" :name="wallpaper.uploader_name" size="md" />
            <div class="detail-author-copy">
              <strong>{{ wallpaper.uploader_name }}</strong>
              <span>{{ wallpaper.description || '这位分享者还没有填写更多介绍。' }}</span>
            </div>
          </div>

          <div class="detail-actions-panel">
            <a class="primary-action detail-pill-button" :href="wallpaper.image_url" target="_blank" rel="noreferrer">下载</a>
            <RouterLink class="secondary-action detail-icon-button" :to="`/category/${wallpaper.category}`">分类</RouterLink>
          </div>

          <div class="detail-note-card">
            <h3>作品信息</h3>
            <p>{{ wallpaper.file_name }}</p>
            <p>点击下载可直接打开原图地址。</p>
          </div>
        </aside>
      </section>

      <section class="detail-section-card">
        <div class="section-head compact">
          <h2>相关标签</h2>
          <p>用于快速查找相似风格的社区作品。</p>
        </div>
        <div class="tag-list">
          <span class="tag">#{{ wallpaper.category }}</span>
          <span v-for="tag in displayTags" :key="tag" class="tag">#{{ tag }}</span>
        </div>
      </section>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { fetchWallpaperDetail } from '@/api/wallpapers'
import StatePanel from '@/components/StatePanel.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import type { Wallpaper } from '@/types'
import { formatFileSize } from '@/utils/format'

const route = useRoute()
const wallpaper = ref<Wallpaper | null>(null)
const loading = ref(true)
const error = ref('')

const displayTags = computed(() => {
  const tags = wallpaper.value?.tags ?? []
  return tags.length > 0 ? tags : [wallpaper.value?.uploader_name ?? 'community', wallpaper.value?.format ?? 'image']
})

const heroStyle = computed(() => ({
  backgroundImage: wallpaper.value ? `linear-gradient(rgba(20,20,22,0.78), rgba(20,20,22,0.9)), url(${wallpaper.value.image_url})` : '',
}))

async function load() {
  loading.value = true
  error.value = ''
  try {
    wallpaper.value = await fetchWallpaperDetail(String(route.params.id))
  } catch (err) {
    error.value = err instanceof Error ? err.message : '未知错误'
  } finally {
    loading.value = false
  }
}

function formatDate(value: string) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }
  return date.toLocaleDateString('zh-CN')
}

watch(() => route.params.id, load)
onMounted(load)
</script>
