<script setup lang="ts">
import { computed } from 'vue'
import MIcon from './MIcon.vue'

const props = withDefaults(
  defineProps<{
    page: number
    pageCount: number
    siblings?: number
    ariaLabel?: string
  }>(),
  { siblings: 1, ariaLabel: '分页' },
)

const emit = defineEmits<{ 'update:page': [value: number] }>()

type Entry = number | 'ellipsis-start' | 'ellipsis-end'

const entries = computed<Entry[]>(() => {
  const total = props.pageCount
  const current = props.page
  if (total <= 0) return []
  const window = props.siblings * 2 + 5
  if (total <= window) return Array.from({ length: total }, (_, i) => i + 1)

  const left = Math.max(current - props.siblings, 1)
  const right = Math.min(current + props.siblings, total)
  const showStart = left > 2
  const showEnd = right < total - 1

  const result: Entry[] = [1]
  if (showStart) result.push('ellipsis-start')
  for (let i = Math.max(left, 2); i <= Math.min(right, total - 1); i += 1) result.push(i)
  if (showEnd) result.push('ellipsis-end')
  result.push(total)
  return result
})

function go(page: number) {
  if (page < 1 || page > props.pageCount || page === props.page) return
  emit('update:page', page)
}
</script>

<template>
  <nav :aria-label="ariaLabel" class="flex flex-wrap items-center justify-center gap-0.5 sm:gap-1">
    <button
      type="button"
      class="flex h-9 w-9 items-center justify-center rounded-full text-on-surface-variant transition-colors spring-effects-fast hover:bg-on-surface/8 disabled:cursor-not-allowed disabled:opacity-38 sm:h-10 sm:w-10"
      :disabled="page <= 1"
      aria-label="上一页"
      @click="go(page - 1)"
    >
      <MIcon name="chevron_left" :size="24" />
    </button>

    <template v-for="entry in entries" :key="String(entry)">
      <span
        v-if="typeof entry === 'string'"
        class="flex h-9 w-7 items-center justify-center typescale-label-lg text-on-surface-variant sm:h-10 sm:w-10"
        aria-hidden="true"
      >
        …
      </span>
      <button
        v-else
        type="button"
        :aria-current="entry === page ? 'page' : undefined"
        :class="[
          'flex h-9 min-w-9 items-center justify-center rounded-full px-1.5 typescale-label-md transition-colors spring-effects-fast sm:h-10 sm:min-w-10 sm:px-2 sm:typescale-label-lg',
          entry === page
            ? 'bg-secondary-container text-on-secondary-container'
            : 'text-on-surface-variant hover:bg-on-surface/8',
        ]"
        @click="go(entry)"
      >
        {{ entry }}
      </button>
    </template>

    <button
      type="button"
      class="flex h-9 w-9 items-center justify-center rounded-full text-on-surface-variant transition-colors spring-effects-fast hover:bg-on-surface/8 disabled:cursor-not-allowed disabled:opacity-38 sm:h-10 sm:w-10"
      :disabled="page >= pageCount"
      aria-label="下一页"
      @click="go(page + 1)"
    >
      <MIcon name="chevron_right" :size="24" />
    </button>
  </nav>
</template>
