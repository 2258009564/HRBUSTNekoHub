import { onScopeDispose, watch, type Ref } from 'vue'

/**
 * 浮层通用关闭逻辑：点击容器外部或按 Esc 时回调 onDismiss。
 * active 为 false 时不监听，避免全局监听常驻。
 */
export function useDismiss(options: {
  active: Ref<boolean>
  containers: Ref<HTMLElement | null>[]
  onDismiss: () => void
}) {
  function onPointerDown(event: PointerEvent) {
    const target = event.target as Node | null
    if (!target) return
    const inside = options.containers.some((container) => container.value?.contains(target))
    if (!inside) options.onDismiss()
  }

  function onKeyDown(event: KeyboardEvent) {
    if (event.key !== 'Escape') return
    event.stopPropagation()
    options.onDismiss()
  }

  function attach() {
    document.addEventListener('pointerdown', onPointerDown, true)
    document.addEventListener('keydown', onKeyDown, true)
  }

  function detach() {
    document.removeEventListener('pointerdown', onPointerDown, true)
    document.removeEventListener('keydown', onKeyDown, true)
  }

  watch(options.active, (active) => (active ? attach() : detach()), { immediate: true })
  onScopeDispose(detach)
}
