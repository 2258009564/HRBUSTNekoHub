<script setup lang="ts">
import MBanner from './MBanner.vue'

/** 数据表工具条：标题 + 计数 + 搜索/筛选 + 操作；多选时切换为批量操作条。 */
withDefaults(
  defineProps<{
    title?: string
    count?: number
    selectedCount?: number
    selectedLabel?: string
  }>(),
  { selectedCount: 0, selectedLabel: '已选择' },
)

const emit = defineEmits<{ 'clear-selection': [] }>()
</script>

<template>
  <div class="flex flex-col gap-3">
    <MBanner v-if="selectedCount > 0" tone="neutral" icon="checklist">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <span class="typescale-body-md text-on-surface">
          {{ selectedLabel }} <strong>{{ selectedCount }}</strong> 项
        </span>
        <div class="flex flex-wrap items-center gap-2">
          <slot name="selection-actions" />
          <button
            type="button"
            class="rounded-xs px-2 py-1 typescale-label-lg text-primary hover:bg-on-surface/8"
            @click="emit('clear-selection')"
          >
            取消选择
          </button>
        </div>
      </div>
    </MBanner>

    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div class="flex items-baseline gap-2">
        <h2 v-if="title" class="typescale-title-lg text-on-surface">{{ title }}</h2>
        <span v-if="count !== undefined" class="typescale-body-sm text-on-surface-variant">共 {{ count }} 条</span>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <slot name="filters" />
        <slot name="actions" />
      </div>
    </div>
  </div>
</template>
