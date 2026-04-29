<template>
  <div class="user-avatar" :class="size">
    <img v-if="src && !broken" :src="src" :alt="name" class="user-avatar-image" @error="broken = true" />
    <span v-else class="user-avatar-fallback">{{ fallback }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'

const props = withDefaults(defineProps<{
  src?: string
  name: string
  size?: 'sm' | 'md' | 'lg'
}>(), {
  src: '',
  size: 'md',
})

const broken = ref(false)

watch(() => props.src, () => {
  broken.value = false
})

const fallback = computed(() => props.name.trim().slice(0, 1).toUpperCase() || 'U')
</script>
