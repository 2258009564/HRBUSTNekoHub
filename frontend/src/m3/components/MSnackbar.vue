<script setup lang="ts">
import type { SnackbarItem } from '../composables/useSnackbar'

defineProps<{ item: SnackbarItem }>()

const emit = defineEmits<{ dismiss: [] }>()
</script>

<template>
  <div
    role="status"
    aria-live="polite"
    :class="[
      'flex w-full max-w-md items-center gap-3 rounded-xs px-4 py-3 shadow-md',
      item.variant === 'error'
        ? 'bg-error-container text-on-error-container'
        : 'bg-inverse-surface text-inverse-on-surface',
    ]"
  >
    <span class="min-w-0 flex-1 typescale-body-md">{{ item.message }}</span>
    <button
      v-if="item.action"
      type="button"
      :class="[
        'shrink-0 rounded-xs px-2 py-1 typescale-label-lg',
        item.variant === 'error' ? 'text-on-error-container' : 'text-inverse-primary',
      ]"
      @click="
        () => {
          item.action?.onClick()
          emit('dismiss')
        }
      "
    >
      {{ item.action.label }}
    </button>
  </div>
</template>
