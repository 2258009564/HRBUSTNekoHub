/** 导航项（NavigationRail / NavigationBar / NavigationDrawer 共用） */
export interface MNavItem {
  value: string
  label: string
  icon: string
  activeIcon?: string
  badge?: number | string
  disabled?: boolean
}
