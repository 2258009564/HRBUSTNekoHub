import { onScopeDispose } from 'vue'

export function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === 'AbortError'
}

/**
 * 只保留最后一次请求：发起新请求时中止上一个，并丢弃过期响应，
 * 避免快速切换筛选条件时「先发的响应覆盖后发的结果」。
 *
 * run() 在被新请求取代时返回 undefined（不抛错），其它错误照常抛出。
 */
export function useLatestRequest() {
  let controller: AbortController | null = null
  let seq = 0

  async function run<T>(fn: (signal: AbortSignal) => Promise<T>): Promise<T | undefined> {
    controller?.abort()
    const current = new AbortController()
    controller = current
    const mine = ++seq
    try {
      const result = await fn(current.signal)
      return mine === seq ? result : undefined
    } catch (error) {
      if (isAbortError(error)) return undefined
      throw error
    } finally {
      if (mine === seq) controller = null
    }
  }

  function abort() {
    controller?.abort()
    controller = null
    seq += 1
  }

  onScopeDispose(abort)

  return { run, abort }
}
