<script setup lang="ts">
import { computed, useId } from 'vue'

const props = withDefaults(
  defineProps<{
    modelValue: number
    min?: number
    max?: number
    step?: number
    label?: string
    disabled?: boolean
    showValue?: boolean
    displayValue?: string
    valueText?: string
    id?: string
  }>(),
  { min: 0, max: 100, step: 1, showValue: true },
)

const emit = defineEmits<{ 'update:modelValue': [value: number] }>()

const autoId = useId()
const inputId = computed(() => props.id ?? autoId)

function onInput(event: Event) {
  emit('update:modelValue', Number((event.target as HTMLInputElement).value))
}
</script>

<template>
  <div class="flex flex-col gap-1">
    <div v-if="label || showValue" class="flex items-center justify-between">
      <label v-if="label" :for="inputId" class="typescale-label-lg text-on-surface-variant">
        {{ label }}
      </label>
      <span v-if="showValue" class="typescale-label-lg tabular-nums text-on-surface">
        {{ displayValue ?? modelValue }}
      </span>
    </div>
    <input
      :id="inputId"
      type="range"
      class="m3-range w-full"
      :min="min"
      :max="max"
      :step="step"
      :value="modelValue"
      :aria-valuetext="valueText ?? displayValue"
      :disabled="disabled"
      @input="onInput"
    />
  </div>
</template>
