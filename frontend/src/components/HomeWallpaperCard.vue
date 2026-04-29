<template>
  <RouterLink class="home-wallpaper-card" :to="`/wallpaper/${wallpaper.id}`">
    <img class="home-wallpaper-image" :src="wallpaper.thumbnail_url" :alt="wallpaper.title" loading="lazy" />

    <div class="home-wallpaper-overlay">
      <div class="home-wallpaper-tags">
        <span v-for="tag in displayTags" :key="tag" class="tag home-tag">{{ tag }}</span>
      </div>

      <div class="home-wallpaper-center">
        <span class="tag home-tag hero">{{ wallpaper.title }}</span>
        <span class="home-wallpaper-button">前往</span>
      </div>

      <div class="home-wallpaper-meta">
        <span>{{ wallpaper.download_count }} 收藏</span>
        <span>{{ wallpaper.width }}×{{ wallpaper.height }}</span>
        <span>{{ formatFileSize(wallpaper.file_size) }}</span>
      </div>
    </div>
  </RouterLink>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import type { Wallpaper } from '@/types'
import { formatFileSize } from '@/utils/format'

const props = defineProps<{
  wallpaper: Wallpaper
}>()

const displayTags = computed(() => {
  const items = props.wallpaper.tags?.filter(Boolean) ?? []
  if (items.length > 0) {
    return items.slice(0, 6)
  }
  return [props.wallpaper.uploader_name, props.wallpaper.category, props.wallpaper.format.toUpperCase()]
})
</script>
