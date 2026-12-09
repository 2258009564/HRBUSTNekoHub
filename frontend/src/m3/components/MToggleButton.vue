<script setup lang="ts">
import { computed } from 'vue'
import type { IconName } from '../icons'
import { STATE_LAYER } from '../tones'
import MIcon from './MIcon.vue'

/**
 * M3E toggle button：未选中是圆角方，选中后变形为胶囊并换成 tonal 配色。
 */
const props = withDefaults(
  defineProps<{
    selected?: boolean
    icon?: IconName
    size?: 's' | 'm'
    disabled?: boolean
    ariaLabel?: string
  }>(),
  { selected: false, size: 'm' },
)

const emit = defineEmits<{ 'update:selected': [value: boolean] }>()

const classes = computed(() => [
  'inline-flex shrink-0 items-center justify-center gap-2 whitespace-nowrap select-none',
  'transition-[border-radius,background-color,color,border-color] spring-spatial-fast',
  STATE_LAYER,
  'after:rounded-[inherit]',
  props.size === 's' ? 'h-10 px-4 typescale-label-lg' : 'h-14 px-6 typescale-title-md',
  props.disabled
    ? 'cursor-not-allowed border border-on-surface/12 text-on-surface/38'
    : props.selected
      ? 'cursor-pointer rounded-full bg-secondary-container text-on-secondary-container'
      : 'cursor-pointer rounded-md border border-outline text-on-surface-variant',
])

function toggle() {
  if (props.disabled) return
  emit('update:selected', !props.selected)
}
</script>

<template>
  <button
    type="button"
    :class="classes"
    :disabled="disabled"
    :aria-pressed="selected"
    :aria-label="ariaLabel"
    @click="toggle"
  >
    <MIcon v-if="icon" :name="icon" :size="size === 's' ? 20 : 24" :filled="selected" />
    <slot />
  </button>
</template>
