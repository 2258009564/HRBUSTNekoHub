export type BadgeKind = 'verified' | 'verified_banned' | 'banned' | 'none'

export interface User {
  id: number
  email: string
  nickname: string
  major_id?: number | null
  college?: string
  major_name?: string
  grade?: number
  role: 'user' | 'admin'
  is_verified: boolean
  is_banned: boolean
  /** 后端新增的徽章枚举；缺失时前端按 badge_label 兜底 */
  badge?: BadgeKind
  badge_label: string
  created_at: string
}

export interface Major {
  id: number
  college: string
  code: string
  name: string
  is_custom: boolean
  sort_order: number
}

export interface Course {
  id: number
  major_id: number | null
  grade: number
  name: string
  is_custom: boolean
}

export interface Material {
  id: number
  title: string
  description: string
  major_id: number
  college: string
  major_name: string
  course_id?: number
  course_name: string
  grade: number
  file_name: string
  file_size: number
  file_ext: string
  uploader_id: number
  uploader_nickname: string
  uploader_verified: boolean
  uploader_banned: boolean
  uploader_badge: string
  uploader_badge_kind?: BadgeKind
  download_count: number
  created_at: string
  status?: string
  bucket_id?: string
}

export interface MaterialPage {
  items: Material[]
  total: number
  page: number
  page_size: number
}
