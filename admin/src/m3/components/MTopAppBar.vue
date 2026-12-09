<script setup lang="ts">
import { computed } from 'vue'

/**
 * M3 top app bar：small / center / large 三种变体，扁平无阴影，支持穿透毛玻璃顶栏。
 */
const props = withDefaults(
  defineProps<{
    variant?: 'small' | 'center' | 'large'
    title?: string
    sticky?: boolean
    fullWidth?: boolean
    translucent?: boolean
    titleVisibility?: 'always' | 'sm' | 'lg'
  }>(),
  { variant: 'small', sticky: true, fullWidth: false, translucent: false, titleVisibility: 'always' },
)

const classes = computed(() => [
  'relative z-30 w-full shrink-0 pt-[var(--bth-android-top-inset,env(safe-area-inset-top))]',
  props.translucent
    ? 'topbar-translucent pointer-events-none'
    : 'bg-surface',
  props.variant !== 'large' ? 'min-h-16' : '',
  props.sticky ? 'sticky top-0' : '',
])
</script>

<template>
  <header :class="classes">
    <div
      :class="[
        'flex w-full items-center justify-between gap-1.5 pr-3 sm:gap-2 sm:pr-6',
        'pl-[calc(0.75rem+var(--bth-android-leading-avoid,0px))] sm:pl-[calc(1.5rem+var(--bth-android-leading-avoid,0px))]',
        'transition-[padding-left] duration-200 ease-emphasized',
        variant === 'large' ? 'min-h-16' : 'min-h-16',
        fullWidth ? '' : 'mx-auto max-w-7xl',
      ]"
    >
      <div class="pointer-events-auto flex min-w-0 flex-1 items-center gap-1 sm:gap-2 overflow-hidden">
        <slot name="leading" />
      </div>

      <div
        v-if="$slots.title || (variant !== 'large' && title)"
        :class="[
          'pointer-events-auto min-w-0 flex-1',
          titleVisibility === 'sm' ? 'hidden sm:block' : titleVisibility === 'lg' ? 'hidden lg:block' : '',
          variant === 'center' ? 'text-center' : '',
        ]"
      >
        <slot name="title">
          <span v-if="variant !== 'large' && title" class="block truncate typescale-title-lg text-on-surface">
            {{ title }}
          </span>
        </slot>
      </div>

      <div class="pointer-events-auto flex shrink-0 items-center gap-1 sm:gap-2">
        <slot name="trailing" />
      </div>
    </div>

    <div
      v-if="$slots.subbar"
      :class="['pointer-events-auto w-full px-3 sm:px-6', fullWidth ? '' : 'mx-auto max-w-7xl']"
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

    <div v-if="translucent" aria-hidden="true" class="topbar-feather" />
  </header>
</template>

<style scoped>
.topbar-translucent {
  background: rgb(255 248 250 / 0.86);
  background: linear-gradient(
    to bottom,
    color-mix(in oklab, var(--md-sys-color-surface) 72%, transparent) 0%,
    color-mix(in oklab, var(--md-sys-color-surface) 88%, transparent) 58%,
    color-mix(in oklab, var(--md-sys-color-surface) 96%, transparent) 100%
  );
  -webkit-backdrop-filter: blur(14px) saturate(1.12);
  backdrop-filter: blur(14px) saturate(1.12);
}

.topbar-feather {
  position: absolute;
  inset-inline: 0;
  top: 100%;
  height: 22px;
  pointer-events: none;
  background: linear-gradient(
    to bottom,
    color-mix(in oklab, var(--md-sys-color-surface) 96%, transparent) 0%,
    color-mix(in oklab, var(--md-sys-color-surface) 58%, transparent) 42%,
    color-mix(in oklab, var(--md-sys-color-surface) 18%, transparent) 76%,
    transparent 100%
  );
  -webkit-backdrop-filter: blur(10px);
  backdrop-filter: blur(10px);
  -webkit-mask-image: linear-gradient(to bottom, #000 0%, rgb(0 0 0 / 0.55) 45%, transparent 100%);
  mask-image: linear-gradient(to bottom, #000 0%, rgb(0 0 0 / 0.55) 45%, transparent 100%);
}
</style>
