<script setup lang="ts">
import { computed, ref, useId } from 'vue'

/** M3 多行文本框：外置顶标签 + 占位示例 + supporting text + 错误态。 */
const props = withDefaults(
  defineProps<{
    modelValue?: string | null
    label?: string
    rows?: number
    placeholder?: string
    supportingText?: string
    error?: boolean
    errorText?: string
    disabled?: boolean
    readonly?: boolean
    required?: boolean
    maxlength?: number
    name?: string
    id?: string
  }>(),
  { rows: 3 },
)

const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const autoId = useId()
const textareaRef = ref<HTMLTextAreaElement | null>(null)
const inputId = computed(() => props.id ?? autoId)
const supportId = computed(() => `${inputId.value}-support`)
const supportText = computed(() =>
  props.error ? props.errorText || props.supportingText : props.supportingText,
)

function onContainerClick(event: MouseEvent) {
  if (props.disabled) return
  if ((event.target as HTMLElement | null)?.closest('textarea')) return
  textareaRef.value?.focus()
}
</script>

<template>
  <div class="flex w-full flex-col gap-1.5">
    <label v-if="label" :for="inputId" class="typescale-label-lg select-none text-on-surface">
      {{ label }}<span v-if="required" aria-hidden="true" class="text-error"> *</span>
    </label>

    <div
      :class="[
        'relative rounded-lg border px-3.5 py-2.5 transition-[border-color,box-shadow] spring-effects-fast',
        error
          ? 'border-error shadow-[inset_0_0_0_1px_var(--md-sys-color-error)]'
          : 'border-outline hover:border-on-surface-variant focus-within:border-primary focus-within:shadow-[inset_0_0_0_1px_var(--md-sys-color-primary)]',
        disabled ? 'cursor-not-allowed opacity-38' : 'cursor-text',
      ]"
      @click="onContainerClick"
    >
      <textarea
        :id="inputId"
        ref="textareaRef"
        :name="name"
        :rows="rows"
        :value="modelValue ?? ''"
        :placeholder="placeholder"
        :disabled="disabled"
        :readonly="readonly"
        :required="required"
        :maxlength="maxlength"
        :aria-invalid="error || undefined"
        :aria-describedby="supportText ? supportId : undefined"
        class="w-full resize-y bg-transparent outline-none typescale-body-md text-on-surface placeholder:select-none placeholder:text-on-surface-variant/65 disabled:cursor-not-allowed"
        @input="emit('update:modelValue', ($event.target as HTMLTextAreaElement).value)"
      />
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
