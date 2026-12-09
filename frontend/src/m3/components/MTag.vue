<script setup lang="ts">
import type { IconName } from '../icons'
import { TONE_CONTAINER, type Tone } from '../tones'
import MIcon from './MIcon.vue'

const props = withDefaults(
  defineProps<{
    label?: string
    tone?: Tone
    icon?: IconName
  }>(),
  { tone: 'neutral' },
)
</script>

<template>
  <span
    :class="[
      'inline-flex items-center gap-1 rounded-sm px-2 py-0.5 typescale-label-sm whitespace-nowrap',
      TONE_CONTAINER[props.tone],
    ]"
  >
    <MIcon v-if="icon" :name="icon" :size="14" />
    <slot>{{ label }}</slot>
  </span>
</template>
