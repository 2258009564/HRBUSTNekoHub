<script setup lang="ts">
import { computed } from 'vue'
import type { IconName } from '../icons'
import { TONE_CONTAINER, type Tone } from '../tones'
import type { MBannerTone } from '../types'
import MIcon from './MIcon.vue'

const props = withDefaults(
  defineProps<{
    tone?: MBannerTone
    icon?: IconName
    title?: string
  }>(),
  { tone: 'info' },
)

const TONE: Record<MBannerTone, Tone> = {
  info: 'primary',
  warning: 'warning',
  error: 'error',
  success: 'success',
  neutral: 'neutral',
}

const DEFAULT_ICON: Record<MBannerTone, IconName> = {
  info: 'info',
  warning: 'warning',
  error: 'error',
  success: 'check_circle',
  neutral: 'info',
}

const tone = computed(() => TONE[props.tone])
const icon = computed(() => props.icon ?? DEFAULT_ICON[props.tone])
</script>

<template>
  <div
    role="status"
    :class="['flex items-start gap-3 rounded-lg px-4 py-3', TONE_CONTAINER[tone]]"
  >
    <MIcon :name="icon" :size="20" class="mt-0.5" :filled="true" />
    <div class="min-w-0 flex-1">
      <p v-if="title" class="typescale-title-sm">{{ title }}</p>
      <div class="typescale-body-md"><slot /></div>
      <div v-if="$slots.actions" class="mt-2 flex flex-wrap items-center gap-2">
        <slot name="actions" />
      </div>
    </div>
  </div>
</template>
