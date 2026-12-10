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

export function userGradeLabel(grade?: number): string {
  if (!grade || grade < 1 || grade > 5) return '未设置'
  return gradeLabel(grade)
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
