<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'

/**
 * M3 top app bar：small / center / large 三种变体，滚动后从 surface 变为 surface-container 并加阴影。
 */
const props = withDefaults(
  defineProps<{
    variant?: 'small' | 'center' | 'large'
    title?: string
    sticky?: boolean
    fullWidth?: boolean
  }>(),
  { variant: 'small', sticky: true, fullWidth: false },
)

const scrolled = ref(false)

function onScroll() {
  scrolled.value = window.scrollY > 8
}

onMounted(() => {
  onScroll()
  window.addEventListener('scroll', onScroll, { passive: true })
})

onUnmounted(() => window.removeEventListener('scroll', onScroll))

const classes = computed(() => [
  'z-30 w-full pt-[env(safe-area-inset-top)] transition-[background-color,box-shadow] spring-effects-fast',
  props.variant !== 'large' ? 'min-h-16' : '',
  props.sticky ? 'sticky top-0' : '',
  scrolled.value ? 'bg-surface-container shadow-xs' : 'bg-surface',
])
</script>

<template>
  <header :class="classes">
    <div
      :class="[
        'flex w-full items-center justify-between gap-1.5 px-3 sm:gap-2 sm:px-6',
        variant === 'large' ? 'min-h-16' : 'min-h-16',
        fullWidth ? '' : 'mx-auto max-w-7xl',
      ]"
    >
      <div class="flex min-w-0 items-center gap-1.5 sm:gap-2">
        <slot name="leading" />
      </div>

      <div
        v-if="$slots.title || (variant !== 'large' && title)"
        :class="[
          'min-w-0 flex-1',
          variant === 'center' ? 'text-center' : '',
        ]"
      >
        <slot name="title">
          <span v-if="variant !== 'large' && title" class="block truncate typescale-title-lg text-on-surface">
            {{ title }}
          </span>
        </slot>
      </div>

      <div class="flex shrink-0 items-center gap-1 sm:gap-2">
        <slot name="trailing" />
      </div>
    </div>

    <div
      v-if="$slots.subbar"
      :class="['w-full px-3 pb-2.5 sm:px-6', fullWidth ? '' : 'mx-auto max-w-7xl']"
    >
      <slot name="subbar" />
    </div>

    <div
      v-if="variant === 'large'"
      :class="['w-full px-3 pb-4 sm:px-6', fullWidth ? '' : 'mx-auto max-w-7xl']"
    >
      <slot name="large-title">
        <h1 class="typescale-headline-md text-on-surface">{{ title }}</h1>
      </slot>
    </div>
  </header>
</template>
