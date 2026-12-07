<script setup lang="ts">
import { computed } from 'vue'
import type { MCardVariant } from '../types'

const props = withDefaults(
  defineProps<{
    variant?: MCardVariant
    padding?: 'none' | 'sm' | 'md' | 'lg'
    interactive?: boolean
    as?: string
  }>(),
  { variant: 'elevated', padding: 'md', as: 'div' },
)

const VARIANT: Record<MCardVariant, string> = {
  elevated: 'bg-surface-container-low shadow-xs',
  filled: 'bg-surface-container-highest',
  outlined: 'border border-outline-variant bg-surface',
}

const PADDING = {
  none: 'p-0',
  sm: 'p-4',
  md: 'p-5',
  lg: 'p-6',
}

const classes = computed(() => [
  'overflow-hidden rounded-xl transition-[box-shadow,background-color] spring-effects-fast',
  VARIANT[props.variant],
  PADDING[props.padding],
  props.interactive ? 'cursor-pointer hover:shadow-md' : '',
])
</script>

<template>
  <component :is="as" :class="classes">
    <slot name="media" />
    <slot />
    <div v-if="$slots.actions" class="mt-4 flex items-center justify-end gap-2">
      <slot name="actions" />
    </div>
  </component>
</template>
