<script setup lang="ts">
import MIcon from './MIcon.vue'
import MIconButton from './MIconButton.vue'
import MLoadingIndicator from './MLoadingIndicator.vue'

const props = withDefaults(
  defineProps<{
    modelValue: string
    placeholder?: string
    ariaLabel?: string
    loading?: boolean
    disabled?: boolean
    compact?: boolean
  }>(),
  { placeholder: '搜索', ariaLabel: '搜索', compact: false },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  submit: [value: string]
}>()

function onInput(event: Event) {
  emit('update:modelValue', (event.target as HTMLInputElement).value)
}
</script>

<template>
  <form
    role="search"
    :class="[
      'flex w-full items-center rounded-full bg-surface-container-high transition-colors spring-effects-fast focus-within:bg-surface-container-highest',
      compact ? 'h-10 gap-2 px-3.5' : 'h-14 gap-3 px-4',
    ]"
    @submit.prevent="emit('submit', props.modelValue)"
  >
    <MIcon name="search" :size="compact ? 20 : 24" class="shrink-0 text-on-surface-variant" />
    <input
      type="search"
      :class="[
        'min-w-0 flex-1 bg-transparent outline-none text-on-surface placeholder:text-on-surface-variant/70',
        compact ? 'typescale-body-md' : 'typescale-body-lg',
      ]"
      :value="modelValue"
      :placeholder="placeholder"
      :aria-label="ariaLabel"
      :disabled="disabled"
      enterkeyhint="search"
      @input="onInput"
    />
    <MLoadingIndicator v-if="loading" :size="20" color="current" class="text-on-surface-variant" />
    <MIconButton
      v-else-if="modelValue"
      icon="close"
      size="xs"
      aria-label="清空搜索"
      @click="emit('update:modelValue', '')"
    />
    <slot name="trailing" />
  </form>
</template>
