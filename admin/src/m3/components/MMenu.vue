<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { useDismiss } from '../composables/useDismiss'
import { useBackHandler } from '../composables/useBackHandler'

/**
 * M3 菜单：锚定在触发器下方的浮层。
 * 触发器用 #trigger 插槽（拿到 open / toggle），菜单项放默认插槽（用 MMenuItem）。
 */
withDefaults(
  defineProps<{
    align?: 'start' | 'end'
    width?: string
    ariaLabel?: string
  }>(),
  { align: 'start', width: 'min-w-[12rem]' },
)

const open = defineModel<boolean>('open', { default: false })

const root = ref<HTMLElement | null>(null)
const panel = ref<HTMLElement | null>(null)

function close() {
  open.value = false
}

function toggle() {
  open.value = !open.value
}

useDismiss({ active: open, containers: [root], onDismiss: close })
useBackHandler({ active: open, onBack: close })

function items(): HTMLElement[] {
  if (!panel.value) return []
  return Array.from(
    panel.value.querySelectorAll<HTMLElement>('[role="menuitem"]:not([aria-disabled="true"])'),
  )
}

function onKeyDown(event: KeyboardEvent) {
  const list = items()
  if (list.length === 0) return
  const current = list.indexOf(document.activeElement as HTMLElement)
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    list[(current + 1) % list.length]?.focus()
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    list[(current - 1 + list.length) % list.length]?.focus()
  } else if (event.key === 'Home') {
    event.preventDefault()
    list[0]?.focus()
  } else if (event.key === 'End') {
    event.preventDefault()
    list[list.length - 1]?.focus()
  }
}

function onPanelClick(event: MouseEvent) {
  const item = (event.target as HTMLElement).closest('[data-menu-item]')
  if (!item || item.getAttribute('aria-disabled') === 'true') return
  close()
}

watch(open, async (isOpen) => {
  if (!isOpen) return
  await nextTick()
  items()[0]?.focus()
})
</script>

<template>
  <div ref="root" class="relative inline-block">
    <slot name="trigger" :open="open" :toggle="toggle" :close="close" />

    <Transition
      enter-active-class="transition-[transform,opacity] spring-effects-fast"
      enter-from-class="scale-95 opacity-0"
      enter-to-class="scale-100 opacity-100"
      leave-active-class="transition-[transform,opacity] spring-effects-fast"
      leave-from-class="scale-100 opacity-100"
      leave-to-class="scale-95 opacity-0"
    >
      <div
        v-if="open"
        ref="panel"
        :class="[
          'absolute z-50 mt-2 max-w-[calc(100dvw-1.5rem)] overflow-hidden rounded-sm bg-surface-container py-2 shadow-md',
          align === 'end' ? 'right-0' : 'left-0',
          width,
        ]"
        @click="onPanelClick"
        @keydown="onKeyDown"
      >
        <ul role="menu" :aria-label="ariaLabel" class="max-h-[60dvh] overflow-y-auto overscroll-contain">
          <slot :close="close" />
        </ul>
      </div>
    </Transition>
  </div>
</template>
