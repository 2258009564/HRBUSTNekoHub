/**
 * m3 组件库共享的 prop 类型与数据结构。
 * `<script setup>` 不允许 ES 导出，所以统一放这里。
 */
import type { IconName } from './icons'

/* ---------------------------------------------------------------- 变体枚举 */
export type MButtonVariant = 'filled' | 'tonal' | 'elevated' | 'outlined' | 'text'
export type MButtonSize = 'xs' | 's' | 'm' | 'l'
export type MIconButtonVariant = 'standard' | 'filled' | 'tonal' | 'outlined'
export type MIconButtonSize = 'xs' | 's' | 'm' | 'l' | 'xl'
export type MCardVariant = 'elevated' | 'filled' | 'outlined'
export type MChipVariant = 'assist' | 'filter' | 'input' | 'suggestion'
export type MDialogSize = 'sm' | 'md' | 'lg' | 'fullscreen'
export type MSheetSide = 'bottom' | 'start' | 'end'
export type MBannerTone = 'info' | 'warning' | 'error' | 'success' | 'neutral'

/* ---------------------------------------------------------------- 数据结构 */
export interface MFabMenuItem {
  value: string
  label: string
  icon: IconName
  disabled?: boolean
}

export interface MSplitButtonItem {
  value: string
  label: string
  icon?: IconName
  disabled?: boolean
  destructive?: boolean
}

export interface MSelectOption {
  value: string | number
  label: string
  hint?: string
  disabled?: boolean
}

export interface MRadioOption {
  value: string | number
  label: string
  supportingText?: string
  disabled?: boolean
}

export interface MTabItem {
  value: string | number
  label: string
  icon?: IconName
  iconUrl?: string
  badge?: number | string
  disabled?: boolean
}

export interface MSegmentedItem {
  value: string | number
  label: string
  icon?: IconName
  disabled?: boolean
}

export interface MBreadcrumbItem {
  label: string
  to?: string
}

export interface MDataTableColumn {
  key: string
  label: string
  sortable?: boolean
  align?: 'start' | 'end' | 'center'
  width?: string
  class?: string
}
