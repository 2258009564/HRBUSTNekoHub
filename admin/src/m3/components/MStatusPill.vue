<script setup lang="ts">
import { computed } from 'vue'
import { resolveBadge, type BadgeMeta } from '../badges'
import { TONE_CONTAINER } from '../tones'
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
    v-if="isGoldAdmin"
    :title="iconOnly ? '金标管理员' : undefined"
    :aria-label="iconOnly ? '金标管理员' : undefined"
    :class="[
      'gold-admin-badge inline-flex items-center justify-center rounded-full border typescale-emphasized-label-md whitespace-nowrap',
      iconOnly ? 'h-6 w-6 p-0' : 'gap-1 px-2.5 py-0.5',
    ]"
  >
    <MIcon name="workspace_premium" :size="15" :filled="true" />
    <span v-if="!iconOnly">金标管理员</span>
  </span>
  <span
    v-else
    :title="iconOnly ? resolved.label : undefined"
    :aria-label="iconOnly ? resolved.label : undefined"
    :class="[
      'inline-flex items-center justify-center rounded-full typescale-label-md whitespace-nowrap',
      iconOnly ? 'h-6 w-6 p-0' : 'gap-1 px-2.5 py-1',
      TONE_CONTAINER[resolved.tone],
    ]"
  >
    <MIcon :name="resolved.icon" :size="iconOnly ? 14 : 16" :filled="true" />
    <span v-if="!iconOnly">{{ resolved.label }}</span>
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
