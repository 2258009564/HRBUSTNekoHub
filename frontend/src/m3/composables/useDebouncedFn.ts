import { onScopeDispose } from 'vue'

/**
 * 防抖执行：连续调用只在停止 delay 毫秒后执行最后一次。
 * 组件卸载时自动取消，避免卸载后仍触发请求。
 */
export function useDebouncedFn<Args extends unknown[]>(
  fn: (...args: Args) => void,
  delay = 300,
) {
  let timer: number | undefined

  function run(...args: Args) {
    if (timer !== undefined) window.clearTimeout(timer)
    timer = window.setTimeout(() => {
      timer = undefined
      fn(...args)
    }, delay)
  }

  function cancel() {
    if (timer !== undefined) {
      window.clearTimeout(timer)
      timer = undefined
    }
  }

  onScopeDispose(cancel)

  return { run, cancel }
}
