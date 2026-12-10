const API_BASE = (import.meta.env.VITE_API_BASE_URL || '').replace(/\/$/, '')
const TOKEN_KEY = 'nekohub_admin_token'

export function resolveApiUrl(path?: string | null): string {
  if (!path) return ''
  if (/^(https?:|data:|blob:)/i.test(path)) return path
  return `${API_BASE}${path.startsWith('/') ? path : `/${path}`}`
}

export class ApiError extends Error {
  status: number
  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

export interface ApiRequestOptions extends RequestInit {
  /** 401 时不触发全局登出（登录接口本身会返回 401） */
  skipUnauthorized?: boolean
}

type UnauthorizedHandler = () => void
let unauthorizedHandler: UnauthorizedHandler | null = null

/** 注册 401 统一处理（登出 + 跳登录），在 router/index.ts 里注册 */
export function setUnauthorizedHandler(handler: UnauthorizedHandler | null) {
  unauthorizedHandler = handler
}

export async function apiRequest<T>(path: string, options: ApiRequestOptions = {}): Promise<T> {
  const { skipUnauthorized, ...init } = options
  const token = localStorage.getItem(TOKEN_KEY)
  const headers = new Headers(init.headers || {})
  if (!headers.has('Content-Type') && init.body && !(init.body instanceof FormData)) {
    headers.set('Content-Type', 'application/json')
  }
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }

  const res = await fetch(`${API_BASE}${path}`, { ...init, headers })

  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    if (res.status === 401 && !skipUnauthorized) {
      unauthorizedHandler?.()
    }
    throw new ApiError(data.error || `请求失败 (${res.status})`, res.status)
  }
  return data as T
}
