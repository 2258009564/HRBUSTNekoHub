<script setup lang="ts">
import MIcon from './MIcon.vue'

const props = withDefaults(
  defineProps<{
    modelValue?: boolean
    label?: string
    ariaLabel?: string
    disabled?: boolean
    id?: string
  }>(),
  { modelValue: false },
)

const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>()

function toggle() {
  if (props.disabled) return
  emit('update:modelValue', !props.modelValue)
}
</script>

<template>
  <label :class="['inline-flex items-center gap-3', disabled ? 'cursor-not-allowed opacity-38' : 'cursor-pointer']">
    <button
      :id="id"
      type="button"
      role="switch"
      :aria-checked="modelValue"
      :aria-label="ariaLabel || label"
      :disabled="disabled"
      :class="[
        'relative inline-flex h-8 w-13 shrink-0 items-center rounded-full border-2 transition-[background-color,border-color] spring-effects-fast',
        modelValue ? 'border-primary bg-primary' : 'border-outline bg-surface-container-highest',
      ]"
      @click="toggle"
    >
      <span
        :class="[
          'flex items-center justify-center rounded-full transition-[transform,width,height,background-color] spring-spatial-fast',
          modelValue
            ? 'h-6 w-6 translate-x-5 bg-on-primary text-primary'
            : 'h-4 w-4 translate-x-1 bg-outline',
        ]"
      >
        <MIcon v-if="modelValue" name="check" :size="16" />
      </span>
    </button>

    <span v-if="label || $slots.default" class="typescale-body-lg text-on-surface">
      <slot>{{ label }}</slot>
    </span>
  </label>
</template>
