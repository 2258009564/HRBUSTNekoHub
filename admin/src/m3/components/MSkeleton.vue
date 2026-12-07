<script setup lang="ts">
withDefaults(
  defineProps<{
    variant?: 'text' | 'rect' | 'circle'
    lines?: number
    width?: string
    height?: string
  }>(),
  { variant: 'text', lines: 1 },
)
</script>

<template>
  <div v-if="variant === 'text'" class="flex w-full flex-col gap-2" aria-hidden="true">
    <span
      v-for="index in lines"
      :key="index"
      class="m3-animate-shimmer block h-4 rounded-xs bg-surface-container-highest"
      :style="{ width: index === lines && lines > 1 ? '60%' : (width ?? '100%') }"
    />
  </div>
  <span
    v-else
    aria-hidden="true"
    :class="[
      'm3-animate-shimmer block bg-surface-container-highest',
      variant === 'circle' ? 'rounded-full' : 'rounded-md',
    ]"
    :style="{ width: width ?? (variant === 'circle' ? '40px' : '100%'), height: height ?? (variant === 'circle' ? '40px' : '120px') }"
  />
</template>
