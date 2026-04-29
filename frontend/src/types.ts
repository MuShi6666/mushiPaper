export interface Wallpaper {
  id: string
  title: string
  description: string
  image_url: string
  thumbnail_url: string
  category: string
  tags: string[]
  width: number
  height: number
  file_size: number
  format: string
  download_count: number
  uploader_name: string
  uploader_avatar_url: string
  file_name: string
  created_at: string
  updated_at: string
}

export interface WallpaperListResponse {
  items: Wallpaper[]
  page: number
  page_size: number
  total: number
}

export interface User {
  id: string
  username: string
  display_name: string
  email: string
  avatar_url: string
  created_at: string
  updated_at: string
}

export interface AuthResult {
  token: string
  user: User
}
