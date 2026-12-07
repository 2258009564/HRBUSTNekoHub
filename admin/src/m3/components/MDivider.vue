<script setup lang="ts">
withDefaults(
  defineProps<{
    vertical?: boolean
    inset?: boolean
  }>(),
  { vertical: false, inset: false },
)
</script>

<template>
  <div
    role="separator"
    :aria-orientation="vertical ? 'vertical' : 'horizontal'"
    :class="[
      'bg-outline-variant',
      vertical ? 'w-px self-stretch' : 'h-px w-full',
      inset && !vertical ? 'mx-4 w-auto' : '',
    ]"
  />
</template>
