<script setup lang="ts">
import { useSnackbar } from '../composables/useSnackbar'
import MSnackbar from './MSnackbar.vue'

/** 全局 Snackbar 宿主：挂在应用根节点一次即可。 */
const { items, dismiss } = useSnackbar()
</script>

<template>
  <div
    class="pointer-events-none fixed inset-x-0 bottom-[max(1rem,env(safe-area-inset-bottom))] z-[60] flex flex-col items-center gap-2 px-3 sm:px-4"
    aria-live="polite"
  >
    <TransitionGroup
      enter-active-class="transition-[transform,opacity] spring-spatial-default"
      enter-from-class="translate-y-4 opacity-0"
      enter-to-class="translate-y-0 opacity-100"
      leave-active-class="transition-[transform,opacity] spring-effects-fast"
      leave-from-class="translate-y-0 opacity-100"
      leave-to-class="translate-y-4 opacity-0"
    >
      <div v-for="item in items" :key="item.id" class="pointer-events-auto w-full max-w-md">
        <MSnackbar :item="item" @dismiss="dismiss(item.id)" />
      </div>
    </TransitionGroup>
  </div>
</template>
