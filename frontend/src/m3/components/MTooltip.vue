<script setup lang="ts">
import { useId } from 'vue'

const props = withDefaults(defineProps<{ text: string; placement?: 'top' | 'bottom' }>(), {
  placement: 'top',
})

const id = useId()
</script>

<template>
  <span class="group relative inline-flex" :aria-describedby="id">
    <slot />
    <span
      :id="id"
      role="tooltip"
      :class="[
        'pointer-events-none absolute left-1/2 z-50 -translate-x-1/2 rounded-xs bg-inverse-surface px-2 py-1 typescale-body-sm whitespace-nowrap text-inverse-on-surface opacity-0 transition-opacity spring-effects-fast group-hover:opacity-100 group-has-[:focus-visible]:opacity-100',
        props.placement === 'top' ? 'bottom-full mb-1' : 'top-full mt-1',
      ]"
    >
      {{ props.text }}
    </span>
  </span>
</template>
