export interface BetterHRBUSTBridge {
  getPlatform?: () => string
  getClientDetectToken?: () => string
  getQuickLoginToken?: () => string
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
