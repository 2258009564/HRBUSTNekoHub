<script setup lang="ts">
import { computed } from 'vue'

/**
 * Material Symbols 图标（自托管变量字体）。
 * 通过 font-variation-settings 控制 FILL / wght / GRAD / opsz 四个轴。
 */
const props = withDefaults(
  defineProps<{
    name: string
    filled?: boolean
    weight?: number
    grade?: number
    opsz?: number
    size?: number | string
    /** 提供后作为无障碍名称（role="img"），否则对读屏隐藏 */
    label?: string
  }>(),
  { filled: false, weight: 400, grade: 0, opsz: 24, size: 24 },
)

const style = computed(() => ({
  fontSize: typeof props.size === 'number' ? `${props.size}px` : props.size,
  fontVariationSettings: `'FILL' ${props.filled ? 1 : 0}, 'wght' ${props.weight}, 'GRAD' ${props.grade}, 'opsz' ${props.opsz}`,
}))
</script>

<template>
  <span
    class="material-symbols-outlined shrink-0 leading-none select-none"
    :style="style"
    :role="label ? 'img' : undefined"
    :aria-label="label"
    :aria-hidden="label ? undefined : true"
    >{{ name }}</span
  >
</template>
