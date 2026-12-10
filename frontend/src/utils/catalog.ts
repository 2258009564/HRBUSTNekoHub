import type { Course, Major } from '../types'

export const ACADEMIC_GRADES = [
  { value: 1, label: '大一' },
  { value: 2, label: '大二' },
  { value: 3, label: '大三' },
  { value: 4, label: '大四' },
] as const

export const USER_GRADES = [
  ...ACADEMIC_GRADES,
  { value: 5, label: '已毕业' },
] as const

export function studentSelectableMajors(majors: Major[]): Major[] {
  const filtered = majors.filter((major) => major.code !== 'GENERAL')
  return filtered.length > 0 ? filtered : majors
}

export function listColleges(majors: Major[]): string[] {
  return Array.from(new Set(majors.map((major) => major.college)))
}

export function filterMajorsByCollege(majors: Major[], college: string): Major[] {
  return college ? majors.filter((major) => major.college === college) : majors
}

const PUBLIC_COURSE_KEYWORDS = [
  '高等数学',
  '高数',
  '微积分',
  '线性代数',
  '概率论',
  '数理统计',
  '复变函数',
  '大学物理',
  '大物',
  '大学英语',
  '思想道德',
  '思修',
  '中国近现代史',
  '近代史',
  '马克思主义基本原理',
  '马原',
  '毛泽东思想',
  '毛概',
  '习近平新时代',
  '习概',
  '形势与政策',
  '大学生心理健康',
  '大学体育',
  '军事理论',
  '工程制图',
  'c语言',
  '程序设计基础',
]

export function looksLikeGeneralCourseName(name: string): boolean {
  const norm = name.trim().toLowerCase()
  if (norm.length < 2) return false
  return PUBLIC_COURSE_KEYWORDS.some((kw) => norm.includes(kw))
}

export function isCourseVisibleToMajor(course: Course, targetMajorId: number | null | undefined): boolean {
  if (!targetMajorId) return false
  if (course.share_scope === 'all') return true
  if (course.major_id === null || course.major_id === targetMajorId) return true
  return Boolean(course.shared_major_ids?.includes(targetMajorId))
}

export function formatCourseShareLabel(course: Course): string {
  if (course.share_scope === 'all' || course.major_id === null) {
    return '全校通用'
  }
  const count = course.shared_majors?.length || course.shared_major_ids?.length || 0
  if (course.share_scope === 'shared' && count > 1) {
    return `${count} 个专业共享`
  }
  return course.major_name || '仅本专业'
}
