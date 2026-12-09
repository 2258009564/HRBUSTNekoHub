<script setup lang="ts">
import type { MTabItem } from '../types'
import MIcon from './MIcon.vue'

const props = withDefaults(
  defineProps<{
    modelValue: string | number
    items: MTabItem[]
    variant?: 'primary' | 'secondary'
    ariaLabel?: string
  }>(),
  { variant: 'primary', ariaLabel: '标签页' },
)

const emit = defineEmits<{ 'update:modelValue': [value: string | number] }>()
</script>

<template>
  <div
    role="tablist"
    :aria-label="ariaLabel"
    :class="[
      'flex w-full overflow-x-auto',
      variant === 'primary' ? 'border-b border-outline-variant' : 'gap-1',
    ]"
  >
    <button
      v-for="item in items"
      :key="String(item.value)"
      type="button"
      role="tab"
      :aria-selected="item.value === modelValue"
      :disabled="item.disabled"
      :class="[
        'flex shrink-0 items-center justify-center gap-2 px-4 transition-colors spring-effects-fast',
        variant === 'primary' ? 'h-12 border-b-2' : 'h-10 rounded-full',
        item.disabled ? 'cursor-not-allowed opacity-38' : 'cursor-pointer',
        item.value === modelValue
          ? variant === 'primary'
            ? 'border-primary text-primary'
            : 'bg-secondary-container text-on-secondary-container'
          : variant === 'primary'
            ? 'border-transparent text-on-surface-variant hover:text-on-surface'
            : 'text-on-surface-variant hover:bg-on-surface/8',
      ]"
      @click="emit('update:modelValue', item.value)"
    >
      <MIcon
        v-if="item.icon"
        :name="item.icon"
        :size="20"
        :filled="item.value === modelValue"
      />
      <img
        v-else-if="item.iconUrl"
        :src="item.iconUrl"
        alt=""
        class="h-5 w-5 shrink-0 rounded-md object-contain"
      />
      <span :class="variant === 'primary' ? 'typescale-title-sm' : 'typescale-label-lg'">
        {{ item.label }}
      </span>
      <span
        v-if="item.badge !== undefined"
        class="flex h-4 min-w-4 items-center justify-center rounded-full bg-error px-1 typescale-label-sm text-on-error"
      >
        {{ item.badge }}
      </span>
    </button>
  </div>
</template>
