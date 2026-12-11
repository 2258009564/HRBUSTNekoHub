<script setup lang="ts">
import { ref } from 'vue'
import { MButton, MLoadingIndicator } from '../m3'

defineProps<{
  hasMore: boolean
  loadingMore: boolean
  hasItems: boolean
  error?: string
  compact?: boolean
  doneText?: string
}>()

const emit = defineEmits<{
  retry: []
}>()

const sentinelRef = ref<HTMLElement | null>(null)

defineExpose({
  sentinelRef,
})
</script>

<template>
  <div :class="['flex flex-col items-center justify-center', compact ? 'py-3' : 'py-5']">
    <!-- 触底哨兵：只要还有更多内容且未出错就保持挂载 -->
    <div
      v-if="hasMore && !error"
      ref="sentinelRef"
      aria-hidden="true"
      class="h-px w-full pointer-events-none"
    />

    <div
      v-if="loadingMore"
      class="flex items-center gap-2 typescale-body-sm text-on-surface-variant"
    >
      <MLoadingIndicator :size="compact ? 20 : 24" />
      <span>正在加载更多…</span>
    </div>

    <div
      v-else-if="error && hasItems"
      class="flex flex-wrap items-center justify-center gap-2 typescale-body-sm text-error"
    >
      <span>{{ error }}</span>
      <MButton variant="tonal" size="xs" @click="emit('retry')">重试</MButton>
    </div>

    <div
      v-else-if="!hasMore && hasItems"
      class="flex items-center gap-3 typescale-label-md text-on-surface-variant/75"
    >
      <span class="h-px w-8 bg-outline-variant/50" />
      <span>{{ doneText || '已加载全部内容' }}</span>
      <span class="h-px w-8 bg-outline-variant/50" />
    </div>
  </div>
</template>
