<template>
  <RouterLink class="community-post" :to="`/wallpaper/${wallpaper.id}`">
    <div class="community-post-head">
      <UserAvatar :src="wallpaper.uploader_avatar_url" :name="wallpaper.uploader_name" size="sm" />
      <div class="community-post-user">
        <strong>{{ wallpaper.uploader_name }}</strong>
        <span>{{ wallpaper.category }}</span>
      </div>
    </div>

    <div class="community-post-image-wrap" :style="imageStyle">
      <img class="community-post-image" :src="wallpaper.thumbnail_url" :alt="wallpaper.title" loading="lazy" />
    </div>

    <div class="community-post-body">
      <div class="community-post-title-row">
        <h3>{{ wallpaper.title }}</h3>
        <span class="category">{{ wallpaper.format.toUpperCase() }}</span>
      </div>
      <p>{{ wallpaper.description || '这位分享者暂时还没有写描述。' }}</p>
      <div class="meta">
        <span>{{ wallpaper.width }} × {{ wallpaper.height }}</span>
        <span>{{ formatFileSize(wallpaper.file_size) }}</span>
      </div>
    </div>
  </RouterLink>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import type { Wallpaper } from '@/types'
import UserAvatar from '@/components/UserAvatar.vue'
import { formatFileSize } from '@/utils/format'

const props = defineProps<{
  wallpaper: Wallpaper
}>()

const imageStyle = computed(() => ({
  aspectRatio: props.wallpaper.width > 0 && props.wallpaper.height > 0
    ? `${props.wallpaper.width} / ${props.wallpaper.height}`
    : '4 / 3',
}))
</script>
