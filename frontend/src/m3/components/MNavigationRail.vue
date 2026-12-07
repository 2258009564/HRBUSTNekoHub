<script setup lang="ts">
import { computed } from 'vue'
import type { MNavItem } from '../nav'
import MIcon from './MIcon.vue'

/**
 * M3E navigation rail：collapsed（图标下标签，96dp 宽）与 expanded（标签在右侧，220dp 宽）。
 */
const props = withDefaults(
  defineProps<{
    modelValue: string
    items: MNavItem[]
    expanded?: boolean
    ariaLabel?: string
  }>(),
  { expanded: false, ariaLabel: '主导航' },
)

const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const active = computed(() => props.items.find((item) => item.value === props.modelValue))
</script>

<template>
  <nav
    :aria-label="ariaLabel"
    :class="[
      'flex h-full shrink-0 flex-col gap-2 border-r border-outline-variant/40 bg-surface py-3 transition-[width] spring-spatial-default',
      expanded ? 'w-56' : 'w-24',
    ]"
  >
    <div v-if="$slots.fab" class="flex justify-center px-2 pb-2">
      <slot name="fab" />
    </div>

    <button
      v-for="item in items"
      :key="item.value"
      type="button"
      :disabled="item.disabled"
      :aria-current="item.value === modelValue ? 'page' : undefined"
      :class="[
        'group flex w-full items-center gap-4 px-2 transition-colors spring-effects-fast',
        expanded ? 'h-14 flex-row justify-start rounded-full px-4' : 'flex-col justify-center gap-1 rounded-lg py-2',
        item.disabled ? 'cursor-not-allowed opacity-38' : 'cursor-pointer hover:bg-on-surface/8',
        item.value === modelValue ? 'text-on-surface' : 'text-on-surface-variant',
      ]"
      @click="emit('update:modelValue', item.value)"
    >
      <span
        :class="[
          'relative flex h-8 w-14 shrink-0 items-center justify-center rounded-full transition-[background-color] spring-effects-fast',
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

      <span
        :class="[
          'truncate typescale-label-md',
          item.value === modelValue ? 'font-bold' : '',
        ]"
      >
        {{ item.label }}
      </span>
    </button>

    <div v-if="$slots.footer" class="mt-auto flex justify-center px-2 pt-2">
      <slot name="footer" />
    </div>
  </nav>
</template>
