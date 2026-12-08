<script setup lang="ts">
import type { MNavItem } from '../nav'
import MIcon from './MIcon.vue'

/** M3 navigation bar：移动端底部导航，3–5 个目的地。 */
const props = withDefaults(
  defineProps<{
    modelValue: string
    items: MNavItem[]
    ariaLabel?: string
  }>(),
  { ariaLabel: '主导航' },
)

const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
</script>

<template>
  <nav
    :aria-label="ariaLabel"
    class="fixed inset-x-0 bottom-0 z-30 flex min-h-20 items-start justify-around border-t border-outline-variant/40 bg-surface-container px-2 pt-3 pb-[max(0.5rem,env(safe-area-inset-bottom))]"
  >
    <button
      v-for="item in items"
      :key="item.value"
      type="button"
      :disabled="item.disabled"
      :aria-current="item.value === modelValue ? 'page' : undefined"
      :class="[
        'flex min-w-0 flex-1 flex-col items-center gap-1',
        item.disabled ? 'cursor-not-allowed opacity-38' : 'cursor-pointer',
        item.value === modelValue ? 'text-on-surface' : 'text-on-surface-variant',
      ]"
      @click="emit('update:modelValue', item.value)"
    >
      <span
        :class="[
          'relative flex h-8 w-14 items-center justify-center rounded-full transition-[background-color] spring-effects-fast',
          item.value === modelValue ? 'bg-secondary-container text-on-secondary-container' : '',
        ]"
      >
        <MIcon
          :name="item.value === modelValue ? (item.activeIcon ?? item.icon) : item.icon"
          :size="24"
          :filled="item.value === modelValue"
        />
        <span
          v-if="item.badge !== undefined"
          class="absolute -top-1 right-1 flex h-4 min-w-4 items-center justify-center rounded-full bg-error px-1 typescale-label-sm text-on-error"
        >
          {{ item.badge }}
        </span>
      </span>
      <span class="max-w-full truncate typescale-label-md">{{ item.label }}</span>
    </button>
  </nav>
</template>
