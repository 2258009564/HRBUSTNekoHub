export interface BetterHRBUSTBridge {
  getPlatform?: () => string
  getClientDetectToken?: () => string
  getQuickLoginToken?: () => string
  /** 仅在 Android 客户端提供：控制外壳左上角原生返回按钮的显示 */
  setShellBackVisible?: (visible: boolean) => void
}

declare global {
  interface Window {
    BetterHRBUSTAndroidBridge?: BetterHRBUSTBridge
    BetterHRBUSTDesktopBridge?: BetterHRBUSTBridge
  }
}

export interface BetterHRBUSTMatchedAccount {
  id: number
  nickname: string
  avatar_url?: string
  email_masked?: string
  is_verified: boolean
  is_banned: boolean
  badge?: string
  badge_label?: string
}

/**
 * 仅在 BetterHRBUST Android 端内嵌 WebView 中返回 true；
 * 桌面端、PC 浏览器、普通手机浏览器均返回 false，确保特调顶栏严格隔离。
 */
export function isBetterHRBUSTAndroid(): boolean {
  if (typeof window === 'undefined' || typeof navigator === 'undefined') return false
  if (navigator.userAgent.includes('BetterHRBUST-Android')) return true
  if (document.documentElement.classList.contains('bth-android')) return true
  try {
    return window.BetterHRBUSTAndroidBridge?.getPlatform?.() === 'android'
  } catch {
    return false
  }
}

/**
 * 仅在 BetterHRBUST 客户端（Android 或桌面端）内嵌 WebView 中返回 true。
 */
export function isBetterHRBUSTClient(): boolean {
  if (typeof window === 'undefined' || typeof navigator === 'undefined') return false
  if (isBetterHRBUSTAndroid()) return true
  if (navigator.userAgent.includes('BetterHRBUST')) return true
  return Boolean(window.BetterHRBUSTDesktopBridge)
}

function activeBridge(): BetterHRBUSTBridge | undefined {
  if (typeof window === 'undefined') return undefined
  return window.BetterHRBUSTAndroidBridge || window.BetterHRBUSTDesktopBridge
}

export function getClientDetectToken(): string {
  try {
    return activeBridge()?.getClientDetectToken?.() || ''
  } catch {
    return ''
  }
}

export function getQuickLoginToken(): string {
  try {
    return activeBridge()?.getQuickLoginToken?.() || ''
  } catch {
    return ''
  }
}

/**
 * 告知 Android 客户端外壳是否显示左上角原生返回按钮。
 *
 * 仅在网页自身没有返回控件（如首页）时显示；进入二级页面或打开文件预览时隐藏，
 * 避免与网页顶栏的返回箭头重复。旧版客户端没有该桥方法，调用静默忽略。
 */
export function setShellBackVisible(visible: boolean): void {
  if (typeof window === 'undefined') return
  try {
    window.BetterHRBUSTAndroidBridge?.setShellBackVisible?.(visible)
  } catch {
    // 旧版客户端无此方法，忽略
  }
}

export function requestBridgeRefresh(): void {
  if (typeof window === 'undefined') return
  if (window.BetterHRBUSTDesktopBridge && !window.BetterHRBUSTAndroidBridge) {
    try {
      window.location.href = 'betterhrbust://bridge/refresh'
    } catch {
      // ignore navigation refusal
    }
  }
}
