<script setup lang="ts">
import type { IconName } from '../icons'
import MIcon from './MIcon.vue'

withDefaults(
  defineProps<{
    icon?: IconName
    title?: string
    description?: string
  }>(),
  { icon: 'inbox' },
)
</script>

<template>
  <div class="flex flex-col items-center justify-center gap-3 px-6 py-12 text-center">
    <span class="flex h-16 w-16 items-center justify-center rounded-full bg-surface-container-highest">
      <MIcon :name="icon" :size="32" class="text-on-surface-variant" />
    </span>
    <p v-if="title" class="typescale-title-md text-on-surface">{{ title }}</p>
    <p v-if="description" class="max-w-md typescale-body-md text-on-surface-variant">{{ description }}</p>
    <div v-if="$slots.actions" class="mt-2 flex flex-wrap items-center justify-center gap-2">
      <slot name="actions" />
    </div>
  </div>
</template>
