<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import type { IconName } from '../icons'
import { STATE_LAYER } from '../tones'
import MIcon from './MIcon.vue'

const props = withDefaults(
  defineProps<{
    lines?: 1 | 2 | 3
    leadingIcon?: IconName
    trailingIcon?: IconName
    trailingText?: string
    selected?: boolean
    disabled?: boolean
    /** 站内路由跳转 */
    to?: string
    /** 站外链接 */
    href?: string
    ariaLabel?: string
  }>(),
  { lines: 1 },
)

const MIN_HEIGHT: Record<1 | 2 | 3, string> = {
  1: 'min-h-14',
  2: 'min-h-[72px]',
  3: 'min-h-[88px]',
}

const tag = computed<any>(() => (props.to ? RouterLink : props.href ? 'a' : 'div'))

const classes = computed(() => [
  'flex w-full flex-wrap items-center gap-x-3 gap-y-2 px-3 py-3 text-left transition-colors spring-effects-fast sm:flex-nowrap sm:gap-4 sm:px-4',
  MIN_HEIGHT[props.lines],
  props.disabled
    ? 'cursor-not-allowed text-on-surface/38'
    : props.selected
      ? 'bg-secondary-container text-on-secondary-container'
      : 'text-on-surface',
  !props.disabled && (props.to || props.href) ? [STATE_LAYER, 'after:rounded-[inherit]', 'cursor-pointer hover:bg-on-surface/8'] : '',
])
</script>

<template>
  <li class="list-none">
    <component
      :is="tag"
      :to="to"
      :href="href"
      :class="classes"
      :aria-label="ariaLabel"
      :aria-current="selected ? 'true' : undefined"
      :aria-disabled="disabled || undefined"
    >
      <slot name="leading">
        <MIcon v-if="leadingIcon" :name="leadingIcon" :size="24" :filled="selected" />
      </slot>

      <span class="min-w-[140px] flex-1">
        <span class="block truncate typescale-body-lg"><slot /></span>
        <span v-if="$slots.supporting" class="mt-0.5 block truncate typescale-body-sm text-on-surface-variant">
          <slot name="supporting" />
        </span>
      </span>

      <slot name="trailing">
        <span v-if="trailingText" class="typescale-label-lg text-on-surface-variant">{{ trailingText }}</span>
        <MIcon v-if="trailingIcon" :name="trailingIcon" :size="20" class="text-on-surface-variant" />
      </slot>
    </component>
  </li>
</template>
