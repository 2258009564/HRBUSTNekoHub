<script setup lang="ts">
import { computed } from 'vue'
import type { MCardVariant } from '../types'

const props = withDefaults(
  defineProps<{
    variant?: MCardVariant
    padding?: 'none' | 'sm' | 'md' | 'lg'
    interactive?: boolean
    bareMobile?: boolean
    as?: string
  }>(),
  { variant: 'elevated', padding: 'md', bareMobile: false, as: 'div' },
)

const VARIANT: Record<MCardVariant, string> = {
  elevated: 'bg-surface-container-low shadow-xs',
  filled: 'bg-surface-container-highest',
  outlined: 'border border-outline-variant bg-surface',
}

const BARE_MOBILE_VARIANT: Record<MCardVariant, string> = {
  elevated: 'bg-transparent shadow-none md:bg-surface-container-low md:shadow-xs',
  filled: 'bg-transparent md:bg-surface-container-highest',
  outlined: 'border-0 bg-transparent md:border md:border-outline-variant md:bg-surface',
}

const PADDING = {
  none: 'p-0',
  sm: 'p-4',
  md: 'p-5',
  lg: 'p-6',
}

const BARE_MOBILE_PADDING = {
  none: 'p-0',
  sm: 'p-0 md:p-4',
  md: 'p-0 md:p-5',
  lg: 'p-0 md:p-6',
}

const classes = computed(() => [
  'overflow-hidden transition-[box-shadow,background-color] spring-effects-fast',
  props.bareMobile ? 'rounded-none md:rounded-xl' : 'rounded-xl',
  props.bareMobile ? BARE_MOBILE_VARIANT[props.variant] : VARIANT[props.variant],
  props.bareMobile ? BARE_MOBILE_PADDING[props.padding] : PADDING[props.padding],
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
