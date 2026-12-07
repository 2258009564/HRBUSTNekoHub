<script setup lang="ts">
withDefaults(defineProps<{ divided?: boolean; ariaLabel?: string }>(), { divided: false })
</script>

<template>
  <ul
    role="list"
    :aria-label="ariaLabel"
    :class="['w-full', divided ? 'divide-y divide-outline-variant/50' : '']"
  >
    <slot />
  </ul>
</template>
