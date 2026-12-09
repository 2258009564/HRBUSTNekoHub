<script setup lang="ts">
import type { IconName } from '../icons'
import { STATE_LAYER } from '../tones'
import MIcon from './MIcon.vue'

const props = withDefaults(
  defineProps<{
    label?: string
    icon?: IconName
    selected?: boolean
    disabled?: boolean
    destructive?: boolean
  }>(),
  { selected: false },
)

const emit = defineEmits<{ select: [] }>()

function onClick() {
  if (props.disabled) return
  emit('select')
}
</script>

<template>
  <li role="none">
    <button
      type="button"
      role="menuitem"
      data-menu-item
      tabindex="-1"
      :aria-disabled="disabled || undefined"
      :class="[
        'flex w-full items-center gap-3 px-3 py-2.5 text-left typescale-body-lg select-none',
        STATE_LAYER,
        disabled
          ? 'cursor-not-allowed text-on-surface/38'
          : destructive
            ? 'cursor-pointer text-error'
            : 'cursor-pointer text-on-surface',
      ]"
      @click="onClick"
    >
      <MIcon v-if="icon" :name="icon" :size="20" />
      <span class="flex-1"><slot>{{ label }}</slot></span>
      <MIcon v-if="selected" name="check" :size="20" />
    </button>
  </li>
</template>
