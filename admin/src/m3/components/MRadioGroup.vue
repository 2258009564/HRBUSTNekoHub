<script setup lang="ts">
import type { MRadioOption } from '../types'

const props = withDefaults(
  defineProps<{
    modelValue: string | number | null
    options: MRadioOption[]
    name: string
    direction?: 'vertical' | 'horizontal'
    disabled?: boolean
  }>(),
  { direction: 'vertical' },
)

const emit = defineEmits<{ 'update:modelValue': [value: string | number] }>()
</script>

<template>
  <div
    role="radiogroup"
    :class="direction === 'horizontal' ? 'flex flex-wrap gap-4' : 'flex flex-col gap-2'"
  >
    <label
      v-for="option in options"
      :key="String(option.value)"
      :class="[
        'inline-flex items-start gap-3',
        disabled || option.disabled ? 'cursor-not-allowed opacity-38' : 'cursor-pointer',
      ]"
    >
      <span class="relative mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center">
        <input
          :name="name"
          type="radio"
          class="peer sr-only"
          :value="option.value"
          :checked="modelValue === option.value"
          :disabled="disabled || option.disabled"
          @change="emit('update:modelValue', option.value)"
        />
        <span
          :class="[
            'flex h-5 w-5 items-center justify-center rounded-full border-2 transition-[border-color] spring-effects-fast',
            'peer-focus-visible:outline peer-focus-visible:outline-3 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-primary',
            modelValue === option.value ? 'border-primary' : 'border-on-surface-variant hover:border-primary',
          ]"
        >
          <span
            :class="[
              'h-2.5 w-2.5 rounded-full bg-primary transition-[transform] spring-spatial-fast',
              modelValue === option.value ? 'scale-100' : 'scale-0',
            ]"
          />
        </span>
      </span>

      <span class="flex flex-col">
        <span class="typescale-body-lg text-on-surface">{{ option.label }}</span>
        <span v-if="option.supportingText" class="typescale-body-sm text-on-surface-variant">
          {{ option.supportingText }}
        </span>
      </span>
    </label>
  </div>
</template>
