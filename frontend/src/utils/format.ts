export function formatBytes(bytes: number): string {
  if (!bytes || bytes <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1)
  const val = bytes / Math.pow(1024, i)
  return `${val >= 10 || i === 0 ? val.toFixed(0) : val.toFixed(1)} ${units[i]}`
}

export function gradeLabel(grade: number): string {
  switch (grade) {
    case 1:
      return '大一'
    case 2:
      return '大二'
    case 3:
      return '大三'
    case 4:
      return '大四'
    case 5:
      return '已毕业'
    default:
      return '通用'
  }
}

export function formatDateTime(value?: string | null): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }).format(date)
}

export const MATERIAL_TAGS = [
  '历年真题',
  '实验报告',
  '课件PPT',
  '思维导图',
  '学长笔记',
  '课程设计',
  '教材',
  '参考书',
] as const

export const SEMESTER_OPTIONS = [
  '2026-秋',
  '2026-春',
  '2025-秋',
  '2025-春',
  '2024-秋',
  '通用',
] as const

export const DYNAMIC_TAGS = [
  '经验分享',
  '寻资料',
  '课程答疑',
  '勘误提醒',
  '期末冲刺',
] as const

const PREVIEWABLE_EXTS = new Set([
  'pdf',
  'png',
  'jpg',
  'jpeg',
  'md',
  'txt',
  'doc',
  'docx',
  'ppt',
  'pptx',
  'xls',
  'xlsx',
])

export function canPreviewExt(ext?: string): boolean {
  if (!ext) return false
  return PREVIEWABLE_EXTS.has(ext.toLowerCase().replace(/^\./, ''))
}

export async function computeFileSHA256(file: File): Promise<string> {
  if (!globalThis.crypto?.subtle) return ''
  const buf = await file.arrayBuffer()
  const hashBuf = await globalThis.crypto.subtle.digest('SHA-256', buf)
  return Array.from(new Uint8Array(hashBuf))
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('')
}
