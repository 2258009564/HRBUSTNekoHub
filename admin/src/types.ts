export type BadgeKind = 'verified' | 'verified_banned' | 'banned' | 'none'
export type VerificationMethod = 'edu_email' | 'sso' | 'manual' | ''

export interface User {
  id: number
  email: string
  nickname: string
  role: 'user' | 'admin'
  is_verified: boolean
  verification_method?: VerificationMethod
  verified_at?: string | null
  student_id_bound?: boolean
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

export interface Material {
  id: number
  title: string
  description: string
  major_id: number
  college: string
  major_name: string
  course_name: string
  grade: number
  file_name: string
  file_size: number
  file_ext: string
  bucket_id?: string
  status?: string
  uploader_id: number
  uploader_nickname: string
  uploader_badge: string
  uploader_badge_kind?: BadgeKind
  download_count: number
  created_at: string
}

export interface ReportItem {
  id: number
  material_id: number
  material_title: string
  material_status: string
  material_course: string
  material_major: string
  uploader_name: string
  uploader_badge: string
  uploader_badge_kind?: BadgeKind
  reporter_name: string
  reporter_email: string
  reason_type: string
  detail: string
  status: 'pending' | 'resolved_deleted' | 'dismissed'
  admin_note: string
  handled_at?: string
  created_at: string
}

export interface StorageBucket {
  id: string
  name: string
  endpoint: string
  region: string
  bucket: string
  access_key_id: string
  force_path_style: boolean
  quota_bytes: number
  used_bytes: number
  enabled: boolean
  created_at: string
}

export interface Paged<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

export interface BatchResult {
  succeeded: number[]
  failed: { id: number; error: string }[]
  total: number
}

export interface CourseImportItem {
  major_code?: string
  grade: number
  name: string
}
