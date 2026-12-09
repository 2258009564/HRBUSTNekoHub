import type { IconName } from './icons'

/** 导航项（NavigationRail / NavigationBar / NavigationDrawer 共用） */
export interface MNavItem {
  value: string
  label: string
  icon: IconName
  activeIcon?: IconName
  badge?: number | string
  disabled?: boolean
}
