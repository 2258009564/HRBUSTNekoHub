<script setup lang="ts">
import { ref } from 'vue'
import type { IconName } from '../icons'
import type { MButtonSize, MButtonVariant, MSplitButtonItem } from '../types'
import MButton from './MButton.vue'
import MIconButton from './MIconButton.vue'
import MMenu from './MMenu.vue'
import MMenuItem from './MMenuItem.vue'

withDefaults(
  defineProps<{
    items: MSplitButtonItem[]
    variant?: MButtonVariant
    size?: MButtonSize
    icon?: IconName
    disabled?: boolean
    menuAriaLabel?: string
  }>(),
  { variant: 'filled', size: 'm', menuAriaLabel: '更多操作' },
)

const emit = defineEmits<{ select: [value: string] }>()

const open = ref(false)
</script>

<template>
  <div class="inline-flex items-stretch">
    <MButton
      :variant="variant"
      :size="size"
      :icon="icon"
      :disabled="disabled"
      class="rounded-r-none"
    >
      <slot />
    </MButton>

    <MMenu v-model:open="open" align="end">
      <template #trigger="{ toggle }">
        <MIconButton
          :icon="open ? 'arrow_drop_up' : 'arrow_drop_down'"
          :variant="variant === 'filled' ? 'filled' : variant === 'tonal' ? 'tonal' : 'outlined'"
          :size="size === 'xs' ? 'xs' : size === 's' ? 's' : size === 'l' ? 'l' : 'm'"
          :disabled="disabled"
          class="rounded-l-none"
          :aria-label="menuAriaLabel"
          :aria-expanded="open"
          @click="toggle"
        />
      </template>

      <MMenuItem
        v-for="item in items"
        :key="item.value"
        :label="item.label"
        :icon="item.icon"
        :disabled="item.disabled"
        :destructive="item.destructive"
        @select="emit('select', item.value)"
      />
    </MMenu>
  </div>
</template>
