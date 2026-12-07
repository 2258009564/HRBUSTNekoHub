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
  }>(),
  { placeholder: '搜索', ariaLabel: '搜索' },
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
    class="flex h-14 w-full items-center gap-3 rounded-full bg-surface-container-high px-4 transition-colors spring-effects-fast focus-within:bg-surface-container-highest"
    @submit.prevent="emit('submit', props.modelValue)"
  >
    <MIcon name="search" :size="24" class="text-on-surface-variant" />
    <input
      type="search"
      class="min-w-0 flex-1 bg-transparent outline-none typescale-body-lg text-on-surface placeholder:text-on-surface-variant/70"
      :value="modelValue"
      :placeholder="placeholder"
      :aria-label="ariaLabel"
      :disabled="disabled"
      enterkeyhint="search"
      @input="onInput"
    />
    <MLoadingIndicator v-if="loading" :size="20" class="text-on-surface-variant" />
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
