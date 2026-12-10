<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    value?: number | string
    max?: number
    dot?: boolean
    show?: boolean
  }>(),
  { max: 999, dot: false, show: true },
)

const text = computed(() => {
  if (props.dot) return ''
  if (typeof props.value === 'number') return props.value > props.max ? `${props.max}+` : String(props.value)
  return String(props.value ?? '')
})
</script>

<template>
  <span class="relative inline-flex">
    <slot />
    <span
      v-if="show && (dot || text)"
      :class="[
        'pointer-events-none absolute -top-1 -right-1 z-10 flex items-center justify-center rounded-full bg-error typescale-label-sm tabular-nums text-on-error',
        dot ? 'h-2.5 w-2.5' : 'h-4 min-w-4 px-1',
      ]"
      :aria-label="dot ? '有新内容' : `${text} 条`"
    >
      {{ text }}
    </span>
  </span>
</template>
