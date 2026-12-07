/**
 * 全局 Snackbar 队列。模块级状态，页面与 <MSnackbarHost /> 共享同一份队列。
 */
import { readonly, ref } from 'vue'

export type SnackbarVariant = 'default' | 'error'

export interface SnackbarAction {
  label: string
  onClick: () => void
}

export interface SnackbarItem {
  id: number
  message: string
  variant: SnackbarVariant
  duration: number
  action?: SnackbarAction
}

export interface SnackbarOptions {
  variant?: SnackbarVariant
  duration?: number
  action?: SnackbarAction
}

const items = ref<SnackbarItem[]>([])
const timers = new Map<number, number>()
let seq = 0

function dismiss(id: number) {
  const timer = timers.get(id)
  if (timer) {
    window.clearTimeout(timer)
    timers.delete(id)
  }
  items.value = items.value.filter((item) => item.id !== id)
}

function show(message: string, options: SnackbarOptions = {}) {
  const id = ++seq
  const item: SnackbarItem = {
    id,
    message,
    variant: options.variant ?? 'default',
    duration: options.duration ?? 4000,
    action: options.action,
  }
  items.value = [...items.value.slice(-2), item]
  if (item.duration > 0) {
    timers.set(
      id,
      window.setTimeout(() => dismiss(id), item.duration),
    )
  }
  return id
}

export function useSnackbar() {
  return {
    items: readonly(items),
    show,
    dismiss,
    error: (message: string, options: Omit<SnackbarOptions, 'variant'> = {}) =>
      show(message, { ...options, variant: 'error' }),
    clear: () => {
      for (const id of [...timers.keys()]) dismiss(id)
      items.value = []
    },
  }
}
