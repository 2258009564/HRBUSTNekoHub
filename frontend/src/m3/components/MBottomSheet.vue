<script setup lang="ts">
import MSheet from './MSheet.vue'

/** M3 bottom sheet：移动端从底部升起的面板。 */
defineProps<{
  open: boolean
  title?: string
  dismissible?: boolean
  showClose?: boolean
  ariaLabel?: string
}>()

const emit = defineEmits<{ 'update:open': [value: boolean]; close: [] }>()
</script>

<template>
  <MSheet
    :open="open"
    side="bottom"
    :title="title"
    :dismissible="dismissible"
    :show-close="showClose"
    :aria-label="ariaLabel"
    @update:open="emit('update:open', $event)"
    @close="emit('close')"
  >
    <template v-if="$slots.actions" #actions="slotProps">
      <slot name="actions" v-bind="slotProps" />
    </template>
    <slot />
  </MSheet>
</template>
