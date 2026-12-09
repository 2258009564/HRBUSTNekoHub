<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import { useDismiss } from '../composables/useDismiss'
import { useBackHandler } from '../composables/useBackHandler'
import type { MNavItem } from '../nav'
import MIcon from './MIcon.vue'
import MIconButton from './MIconButton.vue'

/**
 * M3 modal navigation drawer：遮罩 + 侧滑面板，用于窄屏下的导航与目录。
 */
const props = withDefaults(
  defineProps<{
    open: boolean
    items?: MNavItem[]
    modelValue?: string
    title?: string
    ariaLabel?: string
  }>(),
  { ariaLabel: '导航抽屉' },
)

const emit = defineEmits<{
  'update:open': [value: boolean]
  'update:modelValue': [value: string]
}>()

const panel = ref<HTMLElement | null>(null)
const isOpen = computed(() => props.open)
let previousFocus: HTMLElement | null = null

function close() {
  emit('update:open', false)
}

useDismiss({ active: isOpen, containers: [panel], onDismiss: close })
useBackHandler({ active: isOpen, onBack: close })

watch(
  () => props.open,
  async (open) => {
    document.body.style.overflow = open ? 'hidden' : ''
    if (open) {
      previousFocus = document.activeElement as HTMLElement | null
      await nextTick()
      panel.value?.querySelector<HTMLElement>('button, a, input')?.focus()
    } else {
      previousFocus?.focus()
      previousFocus = null
    }
  },
)

onUnmounted(() => {
  document.body.style.overflow = ''
})
</script>

<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity spring-effects-default"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity spring-effects-default"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="open"
        aria-hidden="true"
        class="fixed inset-0 z-50 bg-scrim/40"
        @click="close"
      />
    </Transition>

    <Transition
      enter-active-class="transition-transform spring-spatial-default"
      enter-from-class="-translate-x-full"
      enter-to-class="translate-x-0"
      leave-active-class="transition-transform spring-spatial-default"
      leave-from-class="translate-x-0"
      leave-to-class="-translate-x-full"
    >
      <div
        v-if="open"
        role="dialog"
        aria-modal="true"
        :aria-label="title || ariaLabel"
        class="fixed inset-y-0 left-0 z-50 flex w-80 max-w-[85dvw]"
      >
        <nav
          ref="panel"
          :aria-label="ariaLabel"
          class="relative z-10 flex h-full w-full flex-col gap-1 overflow-y-auto overscroll-contain rounded-r-xl bg-surface-container-low px-3 pt-[var(--bth-android-top-inset,max(0.75rem,env(safe-area-inset-top)))] pb-[var(--bth-android-bottom-inset,env(safe-area-inset-bottom))] shadow-lg"
        >
            <div class="flex min-h-16 shrink-0 items-center justify-between gap-2 pr-2 pb-1 pl-[calc(0.5rem+var(--bth-android-leading-avoid,0px))]">
              <slot name="header">
                <span class="typescale-title-md text-on-surface">{{ title }}</span>
              </slot>
              <MIconButton icon="close" aria-label="关闭抽屉" @click="close" />
            </div>

        <slot />

        <button
          v-for="item in items ?? []"
          :key="item.value"
          type="button"
          :disabled="item.disabled"
          :aria-current="item.value === modelValue ? 'page' : undefined"
          :class="[
            'flex h-14 w-full items-center gap-4 rounded-full px-4 text-left transition-colors spring-effects-fast',
            item.disabled ? 'cursor-not-allowed opacity-38' : 'cursor-pointer hover:bg-on-surface/8',
            item.value === modelValue
              ? 'bg-secondary-container text-on-secondary-container'
              : 'text-on-surface-variant',
          ]"
          @click="emit('update:modelValue', item.value)"
        >
          <MIcon
            :name="item.value === modelValue ? (item.activeIcon ?? item.icon) : item.icon"
            :size="24"
            :filled="item.value === modelValue"
          />
          <span class="flex-1 truncate typescale-label-lg">{{ item.label }}</span>
          <span
            v-if="item.badge !== undefined"
            class="flex h-5 min-w-5 items-center justify-center rounded-full bg-error px-1.5 typescale-label-sm text-on-error"
          >
            {{ item.badge }}
          </span>
        </button>

        <div v-if="$slots.footer" class="mt-auto px-2 pt-3">
          <slot name="footer" />
        </div>
        </nav>
      </div>
    </Transition>
  </Teleport>
</template>
