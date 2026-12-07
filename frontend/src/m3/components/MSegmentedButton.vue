<script setup lang="ts">
import type { MSegmentedItem } from '../types'
import MIcon from './MIcon.vue'

/** M3 segmented button：相连的分段选择器，单选；选中项显示 check 图标。 */
const props = withDefaults(
  defineProps<{
    modelValue: string | number
    items: MSegmentedItem[]
    density?: 'default' | 'compact'
    ariaLabel?: string
  }>(),
  { density: 'default', ariaLabel: '分段选择' },
)

const emit = defineEmits<{ 'update:modelValue': [value: string | number] }>()
</script>

<template>
  <div
    role="group"
    :aria-label="ariaLabel"
    class="inline-flex w-full divide-x divide-outline overflow-hidden rounded-full border border-outline"
  >
    <button
      v-for="item in items"
      :key="String(item.value)"
      type="button"
      :aria-pressed="item.value === modelValue"
      :disabled="item.disabled"
      :class="[
        'flex flex-1 items-center justify-center gap-2 whitespace-nowrap transition-colors spring-effects-fast',
        density === 'compact' ? 'h-9 px-3 typescale-label-md' : 'h-10 px-4 typescale-label-lg',
        item.disabled ? 'cursor-not-allowed opacity-38' : 'cursor-pointer',
        item.value === modelValue
          ? 'bg-secondary-container text-on-secondary-container'
          : 'bg-surface text-on-surface hover:bg-on-surface/8',
      ]"
      @click="emit('update:modelValue', item.value)"
    >
      <MIcon v-if="item.value === modelValue" name="check" :size="18" />
      <MIcon v-else-if="item.icon" :name="item.icon" :size="18" />
      <span>{{ item.label }}</span>
    </button>
  </div>
</template>
