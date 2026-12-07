<script setup lang="ts">
import MSheet from './MSheet.vue'

/** M3 side sheet：从右侧滑出的面板，用于详情与编辑。 */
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
    side="end"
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
