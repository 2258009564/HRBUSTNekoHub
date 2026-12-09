<script setup lang="ts">
import { computed, ref } from 'vue'
import { useBackHandler } from '../composables/useBackHandler'
import type { IconName } from '../icons'
import type { MFabMenuItem } from '../types'
import MFab from './MFab.vue'
import MIcon from './MIcon.vue'
import MIconButton from './MIconButton.vue'

const props = withDefaults(
  defineProps<{
    items: MFabMenuItem[]
    icon?: IconName
    closeIcon?: IconName
    ariaLabel?: string
    variant?: 'primary' | 'surface' | 'secondary' | 'tertiary'
  }>(),
  { icon: 'add', closeIcon: 'close', ariaLabel: '展开操作菜单', variant: 'primary' },
)

const emit = defineEmits<{ select: [value: string] }>()

const open = ref(false)

useBackHandler({
  active: open,
  onBack: () => {
    open.value = false
  },
})

const itemClasses = computed(() =>
  props.items.map((_, index) => [
    'flex items-center justify-end gap-3 transition-[transform,opacity] spring-spatial-default',
    open.value ? 'translate-y-0 scale-100 opacity-100' : 'pointer-events-none translate-y-6 scale-90 opacity-0',
  ]),
)

const delays = computed(() => props.items.map((_, index) => `${index * 40}ms`))

function select(item: MFabMenuItem) {
  if (item.disabled) return
  emit('select', item.value)
  open.value = false
}
</script>

<template>
  <div class="flex flex-col items-end gap-3">
    <div
      v-for="(item, index) in items"
      :key="item.value"
      :class="itemClasses[index]"
      :style="{ transitionDelay: delays[index] }"
    >
      <span class="rounded-sm bg-surface-container-high px-3 py-1 typescale-label-lg text-on-surface shadow-xs">
        {{ item.label }}
      </span>
      <MIconButton
        :icon="item.icon"
        variant="tonal"
        size="m"
        :disabled="item.disabled"
        :aria-label="item.label"
        @click="select(item)"
      />
    </div>

    <MFab
      :icon="open ? closeIcon : icon"
      :variant="variant"
      :aria-label="open ? '收起操作菜单' : ariaLabel"
      :aria-expanded="open"
      @click="open = !open"
    />
  </div>
</template>
