<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import { useBackHandler } from '../composables/useBackHandler'
import type { IconName } from '../icons'
import type { MDialogSize } from '../types'
import MIcon from './MIcon.vue'
import MIconButton from './MIconButton.vue'

const props = withDefaults(
  defineProps<{
    open: boolean
    title?: string
    size?: MDialogSize
    dismissible?: boolean
    showClose?: boolean
    icon?: IconName
    ariaLabel?: string
  }>(),
  { size: 'sm', dismissible: true, showClose: true },
)

const emit = defineEmits<{ 'update:open': [value: boolean]; close: [] }>()

const panel = ref<HTMLElement | null>(null)
let previousFocus: HTMLElement | null = null

const SIZE: Record<MDialogSize, string> = {
  sm: 'max-w-md max-h-[calc(100dvh-2rem)] rounded-xl',
  md: 'max-w-lg max-h-[calc(100dvh-2rem)] rounded-xl',
  lg: 'max-w-2xl max-h-[calc(100dvh-2rem)] rounded-2xl',
  fullscreen:
    'h-dvh max-w-none rounded-none pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)]',
}

const panelClass = computed(() => [
  'relative z-10 flex w-full flex-col overflow-hidden bg-surface-container-high shadow-lg',
  SIZE[props.size],
])

function close() {
  emit('update:open', false)
  emit('close')
}

useBackHandler({
  active: () => props.open,
  dismissible: () => props.dismissible,
  onBack: close,
})

function focusables(): HTMLElement[] {
  if (!panel.value) return []
  return Array.from(
    panel.value.querySelectorAll<HTMLElement>(
      'a[href], button:not([disabled]), textarea:not([disabled]), input:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ),
  )
}

function onKeyDown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    if (props.dismissible) {
      event.stopPropagation()
      close()
    }
    return
  }
  if (event.key !== 'Tab') return
  const list = focusables()
  if (list.length === 0) return
  const first = list[0]!
  const last = list[list.length - 1]!
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault()
    last.focus()
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault()
    first.focus()
  }
}

watch(
  () => props.open,
  async (open) => {
    if (open) {
      previousFocus = document.activeElement as HTMLElement | null
      document.body.style.overflow = 'hidden'
      await nextTick()
      focusables()[0]?.focus()
    } else {
      document.body.style.overflow = ''
      previousFocus?.focus()
      previousFocus = null
    }
  },
  { immediate: true },
)

onUnmounted(() => {
  document.body.style.overflow = ''
})
</script>

<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-150"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-150"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="open"
        :class="[
          'fixed inset-0 z-50 flex items-center justify-center',
          size === 'fullscreen' ? 'p-0' : 'p-3 sm:p-4',
        ]"
        @keydown="onKeyDown"
      >
        <div class="absolute inset-0 bg-scrim/40" @click="dismissible && close()" />

        <Transition
          appear
          enter-active-class="transition-[transform,opacity] spring-spatial-default"
          enter-from-class="scale-95 opacity-0"
          enter-to-class="scale-100 opacity-100"
          leave-active-class="transition-[transform,opacity] spring-effects-fast"
          leave-from-class="scale-100 opacity-100"
          leave-to-class="scale-95 opacity-0"
        >
          <div
            ref="panel"
            role="dialog"
            aria-modal="true"
            :aria-label="ariaLabel ?? title"
            :class="panelClass"
          >
            <div v-if="icon" class="flex justify-center pt-6">
              <MIcon :name="icon" :size="24" class="text-primary" />
            </div>

            <div v-if="title || showClose" class="flex items-start justify-between gap-4 px-4 pt-4 sm:px-6 sm:pt-6">
              <h2 class="min-w-0 typescale-headline-sm text-on-surface">{{ title }}</h2>
              <MIconButton
                v-if="showClose"
                icon="close"
                size="s"
                aria-label="关闭"
                class="-mt-1 -mr-2"
                @click="close"
              />
            </div>

            <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain px-4 py-3 typescale-body-md text-on-surface-variant sm:px-6 sm:py-4">
              <slot />
            </div>

            <div v-if="$slots.actions" class="flex flex-wrap items-center justify-end gap-2 px-4 pb-4 sm:px-6 sm:pb-6">
              <slot name="actions" :close="close" />
            </div>
          </div>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>
