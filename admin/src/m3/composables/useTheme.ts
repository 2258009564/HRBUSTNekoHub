/**
 * 主题：light / dark / system，持久化到 localStorage 并同步 <html data-theme>。
 * index.html 里有一段同步脚本用同样的 key 首屏应用主题，避免闪白。
 */
import { computed, effectScope, ref, watch } from 'vue'

export type ThemeMode = 'light' | 'dark' | 'system'
export type ResolvedTheme = 'light' | 'dark'

const STORAGE_KEY = 'nekohub_theme'

function readStored(): ThemeMode {
  try {
    const stored = localStorage.getItem(STORAGE_KEY)
    if (stored === 'light' || stored === 'dark' || stored === 'system') return stored
  } catch {
    /* localStorage 不可用时退回 system */
  }
  return 'system'
}

const mode = ref<ThemeMode>(readStored())
const systemDark = ref(false)
let initialized = false

function apply() {
  const resolved: ResolvedTheme = mode.value === 'system' ? (systemDark.value ? 'dark' : 'light') : mode.value
  const root = document.documentElement
  root.dataset.theme = resolved
  root.style.colorScheme = resolved
  const meta = document.querySelector('meta[name="theme-color"]')
  // 与 BetterHRBUST desktop 的 AppBackgroundLight / AppBackgroundDark 保持一致
  if (meta) meta.setAttribute('content', resolved === 'dark' ? '#0E1117' : '#F5F6FA')
}

function init() {
  if (initialized || typeof window === 'undefined') return
  initialized = true
  // 用独立作用域：主题监听不能绑定在首次调用它的组件上，否则该组件卸载后切换会失效。
  effectScope(true).run(() => {
    const mql = window.matchMedia('(prefers-color-scheme: dark)')
    systemDark.value = mql.matches
    mql.addEventListener('change', (event) => {
      systemDark.value = event.matches
    })
    watch([mode, systemDark], apply, { immediate: true })
  })
}

export function useTheme() {
  init()

  const resolved = computed<ResolvedTheme>(() =>
    mode.value === 'system' ? (systemDark.value ? 'dark' : 'light') : mode.value,
  )

  function setMode(next: ThemeMode) {
    mode.value = next
    try {
      localStorage.setItem(STORAGE_KEY, next)
    } catch {
      /* 忽略写入失败 */
    }
  }

  function toggle() {
    setMode(resolved.value === 'dark' ? 'light' : 'dark')
  }

  function cycle() {
    const order: ThemeMode[] = ['system', 'light', 'dark']
    const index = order.indexOf(mode.value)
    setMode(order[(index + 1) % order.length]!)
  }

  return { mode, resolved, setMode, toggle, cycle }
}
