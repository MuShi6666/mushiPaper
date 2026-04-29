import type { Wallpaper, WallpaperListResponse } from '@/types'
import { request } from './client'

export function fetchWallpapers(params: { keyword?: string; category?: string } = {}) {
  const search = new URLSearchParams()
  if (params.keyword) search.set('keyword', params.keyword)
  if (params.category) search.set('category', params.category)
  const query = search.toString()
  return request<WallpaperListResponse>(`/community/wallpapers${query ? `?${query}` : ''}`)
}

export function fetchWallpaperDetail(id: string) {
  return request<Wallpaper>(`/wallpapers/${id}`)
}

export function fetchCategories() {
  return request<{ items: string[] }>('/categories')
}

export function uploadWallpaper(formData: FormData) {
  return request<Wallpaper>('/wallpapers/upload', {
    method: 'POST',
    body: formData,
    auth: true,
  })
}
