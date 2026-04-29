<template>
  <section class="stack">
    <div class="section-head">
      <h1>上传壁纸</h1>
      <p>上传时填写壁纸名称和分类，提交后会自动进入社区公开展示。</p>
    </div>

    <StatePanel
      v-if="!ready"
      title="正在检查登录状态"
      description="稍候即可进入上传流程。"
    />

    <div v-else-if="!isAuthenticated" class="stack">
      <StatePanel
        title="需要先登录"
        description="注册或登录后，才可以把自己的壁纸上传到社区。"
      />
      <button class="primary-action inline-action" type="button" @click="openAuthDialog()">去登录 / 注册</button>
    </div>

    <form v-else class="form-card" @submit.prevent="submit">
      <div class="field">
        <label for="title">壁纸名称</label>
        <input id="title" v-model="form.title" class="search" type="text" required />
      </div>

      <div class="field">
        <label for="category">分类</label>
        <input id="category" v-model="form.category" class="search" type="text" placeholder="例如 nature / anime / city" required />
      </div>

      <div class="field">
        <label for="description">描述</label>
        <textarea id="description" v-model="form.description" class="text-area" rows="4" placeholder="简单介绍这张壁纸"></textarea>
      </div>

      <div class="field">
        <label for="file">图片文件</label>
        <input id="file" class="file-input" type="file" accept="image/*" @change="handleFileChange" required />
      </div>

      <p v-if="error" class="error-text">{{ error }}</p>
      <p v-if="successMessage" class="success-text">{{ successMessage }}</p>

      <button class="primary-action submit-button" type="submit" :disabled="submitting">
        {{ submitting ? '上传中...' : '上传到社区' }}
      </button>
    </form>
  </section>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { uploadWallpaper } from '@/api/wallpapers'
import { openAuthDialog } from '@/composables/useAuthDialog'
import { useSession } from '@/composables/useSession'
import StatePanel from '@/components/StatePanel.vue'

const router = useRouter()
const { ready, isAuthenticated } = useSession()

const form = ref({
  title: '',
  category: '',
  description: '',
})
const file = ref<File | null>(null)
const submitting = ref(false)
const error = ref('')
const successMessage = ref('')

function handleFileChange(event: Event) {
  const target = event.target as HTMLInputElement
  file.value = target.files?.[0] ?? null
}

async function submit() {
  error.value = ''
  successMessage.value = ''

  if (!file.value) {
    error.value = '请选择要上传的图片文件'
    return
  }

  const payload = new FormData()
  payload.set('title', form.value.title)
  payload.set('category', form.value.category)
  payload.set('description', form.value.description)
  payload.set('file', file.value)

  submitting.value = true
  try {
    const wallpaper = await uploadWallpaper(payload)
    successMessage.value = '上传成功，正在跳转到详情页。'
    await router.push(`/wallpaper/${wallpaper.id}`)
  } catch (err) {
    error.value = err instanceof Error ? err.message : '上传失败'
  } finally {
    submitting.value = false
  }
}
</script>
