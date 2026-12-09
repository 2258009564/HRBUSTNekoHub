<script setup lang="ts">
import { computed } from 'vue'
import type { IconName } from '../icons'
import { STATE_LAYER } from '../tones'
import type { MChipVariant } from '../types'
import MIcon from './MIcon.vue'

const props = withDefaults(
  defineProps<{
    label?: string
    variant?: MChipVariant
    icon?: IconName
    selected?: boolean
    removable?: boolean
    disabled?: boolean
    ariaLabel?: string
  }>(),
  { variant: 'assist', selected: false },
)

const emit = defineEmits<{
  'update:selected': [value: boolean]
  remove: []
}>()

const isFilter = computed(() => props.variant === 'filter')

const classes = computed(() => [
  'inline-flex h-8 shrink-0 items-center gap-2 rounded-lg px-4 typescale-label-lg select-none',
  'transition-[background-color,color,border-color,border-radius] spring-effects-fast',
  STATE_LAYER,
  'after:rounded-[inherit]',
  props.disabled
    ? 'cursor-not-allowed border border-on-surface/12 text-on-surface/38'
    : props.selected
      ? 'cursor-pointer border border-transparent bg-secondary-container text-on-secondary-container'
      : 'cursor-pointer border border-outline-variant bg-surface-container-low text-on-surface-variant',
])

function onClick() {
  if (props.disabled) return
  if (isFilter.value) emit('update:selected', !props.selected)
}
</script>

<template>
  <button
    type="button"
    :class="classes"
    :disabled="disabled"
    :aria-pressed="isFilter ? selected : undefined"
    :aria-label="ariaLabel"
    @click="onClick"
  >
    <MIcon
      v-if="isFilter && selected"
      name="check"
      :size="18"
      :filled="true"
    />
    <MIcon v-else-if="icon" :name="icon" :size="18" />
    <slot>{{ label }}</slot>
    <span
      v-if="removable"
      class="inline-flex h-5 w-5 items-center justify-center rounded-full hover:bg-on-surface/12"
      role="button"
      aria-label="移除"
      @click.stop="emit('remove')"
    >
      <MIcon name="close" :size="16" />
    </span>
  </button>
</template>
