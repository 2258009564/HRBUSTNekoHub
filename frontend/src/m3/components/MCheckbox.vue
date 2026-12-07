<script setup lang="ts">
import { computed } from 'vue'
import MIcon from './MIcon.vue'

const props = withDefaults(
  defineProps<{
    modelValue?: boolean
    indeterminate?: boolean
    label?: string
    supportingText?: string
    disabled?: boolean
    id?: string
    name?: string
    value?: string
  }>(),
  { modelValue: false, indeterminate: false },
)

const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>()

const checked = computed(() => props.modelValue || props.indeterminate)

function onChange(event: Event) {
  emit('update:modelValue', (event.target as HTMLInputElement).checked)
}
</script>

<template>
  <label
    :class="[
      'inline-flex items-start gap-3',
      disabled ? 'cursor-not-allowed opacity-38' : 'cursor-pointer',
    ]"
  >
    <span class="relative mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center">
      <input
        :id="id"
        :name="name"
        :value="value"
        type="checkbox"
        class="peer sr-only"
        :checked="modelValue"
        :indeterminate.prop="indeterminate"
        :disabled="disabled"
        @change="onChange"
      />
      <span
        :class="[
          'flex h-5 w-5 items-center justify-center rounded-xs transition-[background-color,border-color] spring-effects-fast',
          'peer-focus-visible:outline peer-focus-visible:outline-3 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-primary',
          checked
            ? 'border-2 border-primary bg-primary text-on-primary'
            : 'border-2 border-on-surface-variant bg-transparent hover:border-primary',
        ]"
      >
        <MIcon v-if="indeterminate" name="remove" :size="16" :weight="700" />
        <MIcon v-else-if="modelValue" name="check" :size="16" :weight="700" />
      </span>
    </span>

    <span v-if="label || supportingText || $slots.default" class="flex flex-col">
      <span class="typescale-body-lg text-on-surface"><slot>{{ label }}</slot></span>
      <span v-if="supportingText" class="typescale-body-sm text-on-surface-variant">
        {{ supportingText }}
      </span>
    </span>
  </label>
</template>
