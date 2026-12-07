<script setup lang="ts">
import { RouterLink } from 'vue-router'
import type { MBreadcrumbItem } from '../types'
import MIcon from './MIcon.vue'

defineProps<{ items: MBreadcrumbItem[] }>()
</script>

<template>
  <nav aria-label="面包屑">
    <ol class="flex flex-wrap items-center gap-1 typescale-body-sm text-on-surface-variant">
      <li v-for="(item, index) in items" :key="index" class="flex items-center gap-1">
        <MIcon v-if="index > 0" name="chevron_right" :size="16" />
        <RouterLink
          v-if="item.to && index < items.length - 1"
          :to="item.to"
          class="rounded-xs px-1 hover:bg-on-surface/8 hover:text-on-surface"
        >
          {{ item.label }}
        </RouterLink>
        <span
          v-else
          :aria-current="index === items.length - 1 ? 'page' : undefined"
          :class="index === items.length - 1 ? 'px-1 text-on-surface' : 'px-1'"
        >
          {{ item.label }}
        </span>
      </li>
    </ol>
  </nav>
</template>
