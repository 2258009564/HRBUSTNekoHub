import type { Major } from '../types'

export const ACADEMIC_GRADES = [
  { value: 1, label: '大一' },
  { value: 2, label: '大二' },
  { value: 3, label: '大三' },
  { value: 4, label: '大四' },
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
