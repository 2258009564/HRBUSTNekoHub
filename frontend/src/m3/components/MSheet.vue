<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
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
    panel: 'w-full max-w-2xl rounded-t-xl max-h-[85vh]',
  },
  start: {
    wrapper: 'items-stretch justify-start',
    panel: 'h-full w-96 max-w-[85vw] rounded-r-xl',
  },
  end: {
    wrapper: 'items-stretch justify-end',
    panel: 'h-full w-96 max-w-[85vw] rounded-l-xl',
  },
}

const layout = computed(() => SIDE[props.side])

function close() {
  emit('update:open', false)
  emit('close')
}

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

          <div v-if="title || showClose" class="flex items-center justify-between gap-4 px-6 pt-4">
            <h2 class="typescale-title-lg text-on-surface">{{ title }}</h2>
            <MIconButton v-if="showClose" icon="close" size="s" aria-label="关闭" @click="close" />
          </div>

          <div class="min-h-0 flex-1 overflow-y-auto px-6 py-4">
            <slot />
          </div>

          <div v-if="$slots.actions" class="flex items-center justify-end gap-2 px-6 pb-6">
            <slot name="actions" :close="close" />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
