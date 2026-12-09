<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import { useBackHandler } from '../composables/useBackHandler'
import type { MSheetSide } from '../types'
import MIconButton from './MIconButton.vue'

const props = withDefaults(
  defineProps<{
    open: boolean
    side?: MSheetSide
    title?: string
    dismissible?: boolean
    showClose?: boolean
    ariaLabel?: string
  }>(),
  { side: 'bottom', dismissible: true, showClose: true },
)

const emit = defineEmits<{ 'update:open': [value: boolean]; close: [] }>()

const panel = ref<HTMLElement | null>(null)

const SIDE: Record<MSheetSide, { wrapper: string; panel: string }> = {
  bottom: {
    wrapper: 'items-end justify-center',
    panel: 'w-full max-w-2xl rounded-t-xl max-h-[85dvh] pb-[env(safe-area-inset-bottom)]',
  },
  start: {
    wrapper: 'items-stretch justify-start',
    panel: 'h-full w-96 max-w-[85dvw] rounded-r-xl pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)]',
  },
  end: {
    wrapper: 'items-stretch justify-end',
    panel: 'h-full w-[500px] max-w-[92dvw] rounded-l-xl pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)]',
  },
}

const layout = computed(() => SIDE[props.side])

function close() {
  emit('update:open', false)
  emit('close')
}

useBackHandler({
  active: () => props.open,
  dismissible: () => props.dismissible,
  onBack: close,
})

function onKeyDown(event: KeyboardEvent) {
  if (event.key === 'Escape' && props.dismissible) {
    event.stopPropagation()
    close()
  }
}

watch(
  () => props.open,
  async (open) => {
    document.body.style.overflow = open ? 'hidden' : ''
    if (!open) return
    await nextTick()
    panel.value?.querySelector<HTMLElement>('button, [href], input, textarea, select')?.focus()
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
      <div v-if="open" :class="['fixed inset-0 z-50 flex', layout.wrapper]" @keydown="onKeyDown">
        <div class="absolute inset-0 bg-scrim/40" @click="dismissible && close()" />

        <div
          ref="panel"
          role="dialog"
          aria-modal="true"
          :aria-label="ariaLabel ?? title"
          :class="[
            'relative z-10 flex flex-col overflow-hidden bg-surface-container-low shadow-lg',
            layout.panel,
          ]"
        >
          <div
            v-if="side === 'bottom'"
            class="mx-auto mt-3 h-1 w-8 shrink-0 rounded-full bg-outline-variant"
            aria-hidden="true"
          />

          <div v-if="title || showClose" class="flex items-center justify-between gap-4 px-4 pt-4 sm:px-6">
            <h2 class="min-w-0 truncate typescale-title-lg text-on-surface">{{ title }}</h2>
            <MIconButton v-if="showClose" icon="close" size="s" aria-label="关闭" @click="close" />
          </div>

          <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain px-4 py-3 sm:px-6 sm:py-4">
            <slot />
          </div>

          <div v-if="$slots.actions" class="flex flex-wrap items-center justify-end gap-2 px-4 pb-4 sm:px-6 sm:pb-6">
            <slot name="actions" :close="close" />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
