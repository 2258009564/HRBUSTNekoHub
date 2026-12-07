<script setup lang="ts">
import { computed } from 'vue'
import { useTheme } from '../composables/useTheme'
import type { MIconButtonSize } from '../types'
import MIconButton from './MIconButton.vue'
import MTooltip from './MTooltip.vue'

withDefaults(defineProps<{ size?: MIconButtonSize }>(), { size: 'm' })

const { mode, resolved, cycle } = useTheme()

const icon = computed(() =>
  mode.value === 'system' ? 'brightness_auto' : mode.value === 'dark' ? 'dark_mode' : 'light_mode',
)

const shortLabel = computed(() =>
  mode.value === 'system' ? '跟随系统' : mode.value === 'dark' ? '深色模式' : '浅色模式',
)

const ariaLabel = computed(() => {
  if (mode.value === 'system') {
    return `主题：跟随系统（当前${resolved.value === 'dark' ? '深色' : '浅色'}），点击切换浅色模式`
  }
  if (mode.value === 'light') {
    return '主题：浅色模式，点击切换深色模式'
  }
  return '主题：深色模式，点击切换跟随系统'
})
</script>

<template>
  <MTooltip :text="shortLabel" placement="bottom">
    <MIconButton
      :icon="icon"
      :size="size"
      :aria-label="ariaLabel"
      @click="cycle"
    />
  </MTooltip>
</template>
