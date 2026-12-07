<script setup lang="ts">
import { computed } from 'vue'
import { resolveBadge, type BadgeMeta } from '../badges'
import { TONE_CONTAINER } from '../tones'
import MIcon from './MIcon.vue'

/**
 * 状态胶囊：默认用于用户徽章（传入后端 badge 枚举 + badge_label）。
 * 也可直接传 meta（举报状态、资料状态等）。
 */
const props = withDefaults(
  defineProps<{
    badge?: string | null
    label?: string | null
    meta?: BadgeMeta | { label: string; icon: string; tone: BadgeMeta['tone'] } | null
  }>(),
  {},
)

const resolved = computed(() => props.meta ?? resolveBadge(props.badge, props.label))
</script>

<template>
  <span
    :class="[
      'inline-flex items-center gap-1 rounded-full px-2.5 py-1 typescale-label-md whitespace-nowrap',
      TONE_CONTAINER[resolved.tone],
    ]"
  >
    <MIcon :name="resolved.icon" :size="16" :filled="true" />
    <span>{{ resolved.label }}</span>
  </span>
</template>
