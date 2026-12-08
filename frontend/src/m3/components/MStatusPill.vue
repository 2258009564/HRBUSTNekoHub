<script setup lang="ts">
import { computed } from 'vue'
import { resolveBadge, type BadgeMeta } from '../badges'
import { TONE_ACCENT, TONE_CONTAINER } from '../tones'
import MIcon from './MIcon.vue'

/**
 * 状态胶囊：默认用于用户徽章（传入后端 badge 枚举 + badge_label）。
 * 当 role === 'admin' 或 isAdmin 为 true 时，渲染专属金标认证。
 * 也可直接传 meta（举报状态、资料状态等）。
 */
const props = withDefaults(
  defineProps<{
    badge?: string | null
    label?: string | null
    role?: string | null
    isAdmin?: boolean
    iconOnly?: boolean
    meta?: BadgeMeta | { label: string; icon: string; tone: BadgeMeta['tone'] } | null
  }>(),
  { isAdmin: false, iconOnly: false },
)

const isGoldAdmin = computed(() => props.isAdmin || props.role === 'admin')
const resolved = computed(() => props.meta ?? resolveBadge(props.badge, props.label))
</script>

<template>
  <span
    v-if="iconOnly"
    :title="isGoldAdmin ? '金标管理员' : resolved.label"
    :aria-label="isGoldAdmin ? '金标管理员' : resolved.label"
    :class="[
      'inline-flex shrink-0 items-center justify-center',
      isGoldAdmin ? 'text-[#D99B1E] dark:text-[#FFD24C]' : TONE_ACCENT[resolved.tone],
    ]"
  >
    <MIcon :name="isGoldAdmin ? 'verified' : resolved.icon" :size="18" :filled="true" />
  </span>
  <span
    v-else-if="isGoldAdmin"
    class="gold-admin-badge inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 typescale-emphasized-label-md whitespace-nowrap"
  >
    <MIcon name="verified" :size="16" :filled="true" />
    <span>金标管理员</span>
  </span>
  <span
    v-else
    :class="[
      'inline-flex items-center gap-1 rounded-full px-2.5 py-1 typescale-label-md whitespace-nowrap',
      TONE_CONTAINER[resolved.tone],
    ]"
  >
    <MIcon :name="resolved.icon" :size="16" :filled="true" />
    <span>{{ resolved.label }}</span>
  </span>
</template>

<style scoped>
.gold-admin-badge {
  border-color: #d99b1e;
  background: linear-gradient(135deg, #fff7d1 0%, #ffe082 52%, #ffd043 100%);
  color: #5c3a00;
  box-shadow: 0 1px 3px rgb(217 155 30 / 0.22);
}

:root[data-theme='dark'] .gold-admin-badge {
  border-color: #c9971c;
  background: linear-gradient(135deg, #473300 0%, #664900 100%);
  color: #ffe38a;
  box-shadow: 0 1px 4px rgb(0 0 0 / 0.35);
}

@media (forced-colors: active) {
  .gold-admin-badge {
    border-color: CanvasText;
    background: Canvas;
    color: CanvasText;
  }
}
</style>
