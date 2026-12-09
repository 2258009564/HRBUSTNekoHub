<script setup lang="ts">
import { computed } from 'vue'
import type { IconName } from '../icons'
import { STATE_LAYER } from '../tones'
import type { MButtonSize, MButtonVariant } from '../types'
import MIcon from './MIcon.vue'
import MLoadingIndicator from './MLoadingIndicator.vue'

const props = withDefaults(
  defineProps<{
    variant?: MButtonVariant
    size?: MButtonSize
    tone?: 'primary' | 'error' | 'neutral' | 'favorite'
    icon?: IconName
    iconFilled?: boolean
    trailingIcon?: IconName
    loading?: boolean
    disabled?: boolean
    block?: boolean
    type?: 'button' | 'submit' | 'reset'
    href?: string
    ariaLabel?: string
  }>(),
  { variant: 'filled', size: 'm', tone: 'primary', type: 'button' },
)

const VARIANT: Record<MButtonVariant, string> = {
  filled: 'bg-primary text-on-primary',
  tonal: 'bg-secondary-container text-on-secondary-container',
  elevated: 'bg-surface-container-low text-primary shadow-xs hover:shadow-sm',
  outlined: 'border border-outline bg-transparent text-primary',
  text: 'bg-transparent text-primary',
}

const ERROR_VARIANT: Record<MButtonVariant, string> = {
  filled: 'bg-error text-on-error',
  tonal: 'bg-error-container text-on-error-container',
  elevated: 'bg-surface-container-low text-error shadow-xs hover:shadow-sm',
  outlined: 'border border-error bg-transparent text-error',
  text: 'bg-transparent text-error',
}

const NEUTRAL_VARIANT: Record<MButtonVariant, string> = {
  filled: 'bg-surface-container-high text-on-surface',
  tonal: 'bg-secondary-container text-on-secondary-container',
  elevated: 'bg-surface-container-low text-on-surface-variant shadow-xs hover:shadow-sm',
  outlined: 'border border-outline bg-transparent text-on-surface-variant',
  text: 'bg-transparent text-on-surface-variant',
}

const FAVORITE_VARIANT: Record<MButtonVariant, string> = {
  filled: 'bg-[#D99B1E] text-on-primary dark:bg-[#FFD24C] dark:text-surface',
  tonal: 'bg-[#D99B1E]/15 text-[#D99B1E] dark:bg-[#FFD24C]/15 dark:text-[#FFD24C]',
  elevated: 'bg-surface-container-low text-[#D99B1E] dark:text-[#FFD24C] shadow-xs hover:shadow-sm',
  outlined: 'border border-[#D99B1E] dark:border-[#FFD24C] bg-transparent text-[#D99B1E] dark:text-[#FFD24C]',
  text: 'bg-transparent text-[#D99B1E] dark:text-[#FFD24C]',
}

const DISABLED_VARIANT: Record<MButtonVariant, string> = {
  filled: 'bg-on-surface/12 text-on-surface/38 border-transparent shadow-none',
  tonal: 'bg-on-surface/12 text-on-surface/38 border-transparent shadow-none',
  elevated: 'bg-on-surface/12 text-on-surface/38 border-transparent shadow-none',
  outlined: 'bg-transparent text-on-surface/38 border-on-surface/12',
  text: 'bg-transparent text-on-surface/38',
}

const SIZE: Record<MButtonSize, string> = {
  xs: 'h-8 gap-1.5 px-3 rounded-full typescale-label-lg active:rounded-lg',
  s: 'h-10 gap-2 px-4 rounded-full typescale-label-lg active:rounded-xl',
  m: 'h-14 gap-2 px-6 rounded-full typescale-title-md active:rounded-xl',
  l: 'h-24 gap-3 px-12 rounded-2xl typescale-headline-sm active:rounded-3xl',
}

const ICON_SIZE: Record<MButtonSize, number> = { xs: 18, s: 20, m: 24, l: 32 }

const isDisabled = computed(() => props.disabled || props.loading)

const classes = computed(() => [
  'inline-flex shrink-0 items-center justify-center whitespace-nowrap select-none',
  'transition-[border-radius,box-shadow,background-color,color] spring-effects-fast',
  STATE_LAYER,
  'after:rounded-[inherit]',
  props.block ? 'w-full' : '',
  SIZE[props.size],
  isDisabled.value
    ? `${DISABLED_VARIANT[props.variant]} cursor-not-allowed`
    : `${
        props.tone === 'error'
          ? ERROR_VARIANT[props.variant]
          : props.tone === 'favorite'
            ? FAVORITE_VARIANT[props.variant]
            : props.tone === 'neutral'
              ? NEUTRAL_VARIANT[props.variant]
              : VARIANT[props.variant]
      } cursor-pointer`,
])
</script>

<template>
  <component
    :is="href ? 'a' : 'button'"
    :class="classes"
    :type="href ? undefined : type"
    :href="href"
    :disabled="href ? undefined : isDisabled"
    :aria-disabled="href ? isDisabled : undefined"
    :aria-busy="loading || undefined"
    :aria-label="ariaLabel"
    :tabindex="href && isDisabled ? -1 : undefined"
  >
    <MLoadingIndicator v-if="loading" :size="ICON_SIZE[size]" color="current" label="处理中" />
    <MIcon v-else-if="icon" :name="icon" :size="ICON_SIZE[size]" :filled="iconFilled" />
    <slot />
    <MIcon v-if="trailingIcon" :name="trailingIcon" :size="ICON_SIZE[size]" />
  </component>
</template>
