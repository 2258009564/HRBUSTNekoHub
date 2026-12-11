import { nextTick, onScopeDispose, ref, watch, type Ref } from 'vue'

export interface UseInfiniteScrollOptions {
  /** 底部哨兵元素 ref */
  sentinelRef: Ref<HTMLElement | null>
  /** 触发加载下一页的回调 */
  onLoadMore: () => void | Promise<void>
  /** 是否允许触发（通常为 !loading && !loadingMore && hasMore && !error） */
  enabled: Ref<boolean>
  /** 自定义滚动容器；不传时默认查找 #main-content，找不到则回退到视口 */
  root?: Ref<HTMLElement | null> | (() => HTMLElement | null)
  /** 提前触发的距离，默认底部 240px */
  rootMargin?: string
}

/**
 * 基于 IntersectionObserver 的触底自动加载组合式函数。
 * 支持全页滚动容器（#main-content）与嵌套侧栏滚动容器，
 * 并在单页内容不足一屏时自动补齐后续分页。
 */
export function useInfiniteScroll(options: UseInfiniteScrollOptions) {
  const isIntersecting = ref(false)
  let observer: IntersectionObserver | null = null

  function resolveRoot(): HTMLElement | null {
    if (!options.root) {
      return document.getElementById('main-content')
    }
    return typeof options.root === 'function' ? options.root() : options.root.value
  }

  function disconnect() {
    observer?.disconnect()
    observer = null
  }

  function maybeTrigger() {
    if (!options.enabled.value || !isIntersecting.value) return
    void options.onLoadMore()
  }

  function setupObserver() {
    disconnect()
    const sentinel = options.sentinelRef.value
    if (!sentinel) {
      isIntersecting.value = false
      return
    }

    const rootEl = resolveRoot()
    observer = new IntersectionObserver(
      (entries) => {
        const entry = entries[0]
        isIntersecting.value = Boolean(entry?.isIntersecting)
        maybeTrigger()
      },
      {
        root: rootEl,
        rootMargin: options.rootMargin ?? '0px 0px 240px 0px',
        threshold: 0,
      },
    )
    observer.observe(sentinel)
  }

  watch(
    () => [
      options.sentinelRef.value,
      options.root ? (typeof options.root === 'function' ? options.root() : options.root.value) : null,
    ],
    async () => {
      await nextTick()
      setupObserver()
    },
    { immediate: true, flush: 'post' },
  )

  watch(
    () => options.enabled.value,
    async (enabled) => {
      if (!enabled) return
      await nextTick()
      maybeTrigger()
    },
  )

  onScopeDispose(() => {
    disconnect()
  })

  return {
    isIntersecting,
    reconnect: setupObserver,
  }
}
