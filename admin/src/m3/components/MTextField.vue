<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import type { IconName } from '../icons'
import MIcon from './MIcon.vue'

/**
 * M3 文本框：filled / outlined 两种变体，外置顶标签 + 占位示例 + supporting text + 错误态。
 * 值始终以字符串向外抛出，数字请在父组件用 type="number" + 自行转换。
 */
const props = withDefaults(
  defineProps<{
    modelValue?: string | number | null
    label?: string
    variant?: 'filled' | 'outlined'
    type?: string
    placeholder?: string
    supportingText?: string
    error?: boolean
    errorText?: string
    leadingIcon?: IconName
    trailingIcon?: IconName
    prefix?: string
    suffix?: string
    disabled?: boolean
    readonly?: boolean
    required?: boolean
    autocomplete?: string
    inputmode?: 'none' | 'text' | 'tel' | 'url' | 'email' | 'numeric' | 'decimal' | 'search'
    enterkeyhint?: 'enter' | 'done' | 'go' | 'next' | 'previous' | 'search' | 'send'
    maxlength?: number
    minlength?: number
    name?: string
    id?: string
  }>(),
  { variant: 'outlined', type: 'text' },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  enter: []
}>()

const autoId = useId()
const inputRef = ref<HTMLInputElement | null>(null)
const inputId = computed(() => props.id ?? autoId)
const supportId = computed(() => `${inputId.value}-support`)
const supportText = computed(() =>
  props.error ? props.errorText || props.supportingText : props.supportingText,
)

const containerClass = computed(() => [
  'relative flex min-h-12 w-full items-center gap-2.5 transition-[border-color,box-shadow,background-color] spring-effects-fast',
  props.variant === 'filled'
    ? [
        'rounded-t-lg bg-surface-container-highest px-3.5 py-2',
        props.error
          ? 'shadow-[inset_0_-2px_0_0_var(--md-sys-color-error)]'
          : 'shadow-[inset_0_-1px_0_0_var(--md-sys-color-outline)] focus-within:shadow-[inset_0_-2px_0_0_var(--md-sys-color-primary)]',
      ]
    : [
        'rounded-lg border px-3.5 py-2',
        props.error
          ? 'border-error shadow-[inset_0_0_0_1px_var(--md-sys-color-error)]'
          : 'border-outline hover:border-on-surface-variant focus-within:border-primary focus-within:shadow-[inset_0_0_0_1px_var(--md-sys-color-primary)]',
      ],
  props.disabled ? 'cursor-not-allowed opacity-38' : 'cursor-text',
])

function onInput(event: Event) {
  emit('update:modelValue', (event.target as HTMLInputElement).value)
}

function onContainerClick(event: MouseEvent) {
  if (props.disabled) return
  const target = event.target as HTMLElement | null
  if (target?.closest('button, a, input, textarea, select')) return
  inputRef.value?.focus()
}
</script>

<template>
  <div class="flex w-full flex-col gap-1.5">
    <label v-if="label" :for="inputId" class="typescale-label-lg select-none text-on-surface">
      {{ label }}<span v-if="required" aria-hidden="true" class="text-error"> *</span>
    </label>

    <div :class="containerClass" @click="onContainerClick">
      <MIcon
        v-if="leadingIcon"
        :name="leadingIcon"
        :size="20"
        class="shrink-0 select-none text-on-surface-variant"
      />

      <span v-if="prefix" class="shrink-0 select-none typescale-body-md text-on-surface-variant">{{ prefix }}</span>

      <input
        :id="inputId"
        ref="inputRef"
        :name="name"
        :type="type"
        :value="modelValue ?? ''"
        :placeholder="placeholder"
        :disabled="disabled"
        :readonly="readonly"
        :required="required"
        :autocomplete="autocomplete"
        :inputmode="inputmode"
        :enterkeyhint="enterkeyhint"
        :maxlength="maxlength"
        :minlength="minlength"
        :aria-invalid="error || undefined"
        :aria-describedby="supportText ? supportId : undefined"
        class="min-w-0 flex-1 bg-transparent outline-none typescale-body-md text-on-surface placeholder:select-none placeholder:text-on-surface-variant/65 disabled:cursor-not-allowed"
        @input="onInput"
        @keydown.enter="emit('enter')"
      />

      <span v-if="suffix" class="shrink-0 select-none typescale-body-md text-on-surface-variant">{{ suffix }}</span>

      <slot name="trailing">
        <MIcon
          v-if="trailingIcon"
          :name="trailingIcon"
          :size="20"
          class="shrink-0 select-none text-on-surface-variant"
        />
      </slot>
    </div>

    <p
      v-if="supportText"
      :id="supportId"
      :class="['px-1 select-none typescale-body-sm', error ? 'text-error' : 'text-on-surface-variant']"
    >
      {{ supportText }}
    </p>
  </div>
</template>
