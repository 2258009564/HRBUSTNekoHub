<script setup lang="ts">
import { computed } from 'vue'
import MIcon from './MIcon.vue'

const props = withDefaults(
  defineProps<{
    src?: string
    name?: string
    icon?: string
    size?: 's' | 'm' | 'l'
    alt?: string
  }>(),
  { size: 'm', icon: 'person' },
)

const SIZE = {
  s: 'h-8 w-8 typescale-label-md',
  m: 'h-10 w-10 typescale-label-lg',
  l: 'h-14 w-14 typescale-title-md',
}

const ICON_SIZE = { s: 18, m: 22, l: 28 }

const initials = computed(() => {
  const name = props.name?.trim()
  if (!name) return ''
  return Array.from(name).slice(0, 2).join('').toUpperCase()
})
</script>

<template>
  <span
    :class="[
      'inline-flex shrink-0 items-center justify-center overflow-hidden rounded-full bg-primary-container text-on-primary-container',
      SIZE[size],
    ]"
  >
    <img v-if="src" :src="src" :alt="alt ?? name ?? ''" class="h-full w-full object-cover" />
    <span v-else-if="initials">{{ initials }}</span>
    <MIcon v-else :name="icon" :size="ICON_SIZE[size]" />
  </span>
</template>
