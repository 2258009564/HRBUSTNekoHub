<script setup lang="ts">
import { computed } from 'vue'
import type { IconName } from '../icons'
import { STATE_LAYER } from '../tones'
import MIcon from './MIcon.vue'

export type MFabSize = 'small' | 'medium' | 'large'
export type MFabVariant = 'primary' | 'surface' | 'secondary' | 'tertiary'

const props = withDefaults(
  defineProps<{
    icon: IconName
    label?: string
    size?: MFabSize
    variant?: MFabVariant
    disabled?: boolean
    ariaLabel?: string
    type?: 'button' | 'submit' | 'reset'
  }>(),
  { size: 'medium', variant: 'primary', type: 'button' },
)

const SIZE: Record<MFabSize, string> = {
  small: 'h-10 min-w-10 rounded-lg',
  medium: 'h-14 min-w-14 rounded-xl',
  large: 'h-24 min-w-24 rounded-2xl',
}

const EXTENDED: Record<MFabSize, string> = {
  small: 'gap-2 px-4',
  medium: 'gap-3 px-5',
  large: 'gap-4 px-7',
}

const ICON_SIZE: Record<MFabSize, number> = { small: 24, medium: 24, large: 36 }

const VARIANT: Record<MFabVariant, string> = {
  primary: 'bg-primary-container text-on-primary-container',
  surface: 'bg-surface-container-high text-primary',
  secondary: 'bg-secondary-container text-on-secondary-container',
  tertiary: 'bg-tertiary-container text-on-tertiary-container',
}

const classes = computed(() => [
  'inline-flex shrink-0 items-center justify-center shadow-md select-none',
  'transition-[border-radius,box-shadow,transform] spring-spatial-fast',
  'hover:shadow-lg active:scale-[0.97]',
  STATE_LAYER,
  'after:rounded-[inherit]',
  SIZE[props.size],
  props.label ? EXTENDED[props.size] : '',
  props.label ? 'typescale-label-lg' : '',
  props.disabled ? 'cursor-not-allowed bg-on-surface/12 text-on-surface/38 shadow-none' : `cursor-pointer ${VARIANT[props.variant]}`,
])
</script>

<template>
  <button :class="classes" :type="type" :disabled="disabled" :aria-label="ariaLabel">
    <MIcon :name="icon" :size="ICON_SIZE[size]" :filled="true" />
    <span v-if="label">{{ label }}</span>
  </button>
</template>
