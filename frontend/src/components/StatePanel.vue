<template>
  <div class="state-panel" :class="tone">
    <h3>{{ title }}</h3>
    <p>{{ description }}</p>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  title: string
  description: string
  tone?: 'default' | 'error'
}>()
</script>
