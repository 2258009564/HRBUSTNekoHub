<script setup lang="ts">
import { computed } from 'vue'
import type { IconName } from '../icons'
import { STATE_LAYER } from '../tones'
import type { MIconButtonSize, MIconButtonVariant } from '../types'
import MIcon from './MIcon.vue'

const props = withDefaults(
  defineProps<{
    icon: IconName
    variant?: MIconButtonVariant
    size?: MIconButtonSize
    tone?: 'default' | 'error' | 'favorite'
    /** toggle 模式下选中态；非 toggle 时仅影响图标填充 */
    selected?: boolean
    filled?: boolean
    toggle?: boolean
    disabled?: boolean
    type?: 'button' | 'submit' | 'reset'
    href?: string
    ariaLabel?: string
  }>(),
  { variant: 'standard', size: 'm', tone: 'default', type: 'button' },
)

const emit = defineEmits<{ 'update:selected': [value: boolean] }>()

const SIZE: Record<MIconButtonSize, string> = {
  xs: 'h-8 w-8',
  s: 'h-10 w-10',
  m: 'h-12 w-12',
  l: 'h-14 w-14',
  xl: 'h-[72px] w-[72px]',
}

const ICON_SIZE: Record<MIconButtonSize, number> = { xs: 18, s: 20, m: 24, l: 24, xl: 32 }

const VARIANT: Record<MIconButtonVariant, string> = {
  standard: 'bg-transparent text-on-surface-variant',
  filled: 'bg-primary text-on-primary',
  tonal: 'bg-secondary-container text-on-secondary-container',
  outlined: 'border border-outline bg-transparent text-on-surface-variant',
}

const ERROR_VARIANT: Record<MIconButtonVariant, string> = {
  standard: 'bg-transparent text-error',
  filled: 'bg-error text-on-error',
  tonal: 'bg-error-container text-on-error-container',
  outlined: 'border border-error bg-transparent text-error',
}

const FAVORITE_VARIANT: Record<MIconButtonVariant, string> = {
  standard: 'bg-transparent text-[#D99B1E] dark:text-[#FFD24C]',
  filled: 'bg-[#D99B1E] text-on-primary dark:bg-[#FFD24C] dark:text-surface',
  tonal: 'bg-[#D99B1E]/15 text-[#D99B1E] dark:bg-[#FFD24C]/15 dark:text-[#FFD24C]',
  outlined: 'border border-[#D99B1E] dark:border-[#FFD24C] bg-transparent text-[#D99B1E] dark:text-[#FFD24C]',
}

const SELECTED: Record<MIconButtonVariant, string> = {
  standard: 'bg-secondary-container text-on-secondary-container',
  filled: 'bg-primary text-on-primary',
  tonal: 'bg-secondary-container text-on-secondary-container',
  outlined: 'bg-secondary-container text-on-secondary-container border-transparent',
}

const classes = computed(() => [
  'inline-flex shrink-0 items-center justify-center select-none',
  'transition-[border-radius,background-color,color,border-color] spring-spatial-fast',
  STATE_LAYER,
  'after:rounded-[inherit]',
  SIZE[props.size],
  props.disabled ? 'cursor-not-allowed bg-on-surface/12 text-on-surface/38 border-transparent' : 'cursor-pointer',
  !props.disabled && props.toggle && props.selected ? SELECTED[props.variant] : '',
  !props.disabled && !(props.toggle && props.selected)
    ? (props.tone === 'error'
        ? ERROR_VARIANT[props.variant]
        : props.tone === 'favorite'
          ? FAVORITE_VARIANT[props.variant]
          : VARIANT[props.variant])
    : '',
  // M3E：toggle 图标按钮选中时从圆角方变形为圆
  props.toggle ? (props.selected ? 'rounded-full' : 'rounded-md') : 'rounded-full',
])

function onClick() {
  if (props.disabled) return
  if (props.toggle) emit('update:selected', !props.selected)
}
</script>

<template>
  <component
    :is="href ? 'a' : 'button'"
    :class="classes"
    :type="href ? undefined : type"
    :href="href"
    :disabled="href ? undefined : disabled"
    :aria-disabled="href ? disabled : undefined"
    :aria-pressed="toggle ? selected : undefined"
    :aria-label="ariaLabel"
    @click="onClick"
  >
    <MIcon :name="icon" :size="ICON_SIZE[size]" :filled="filled ?? selected" />
  </component>
</template>
