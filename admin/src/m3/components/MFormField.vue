<script setup lang="ts">
import { computed, useId } from 'vue'

/** 通用表单字段包装：标签 + 控件 + 提示/错误文案。用于复选框、单选、滑块等自绘控件。 */
const props = defineProps<{
  label?: string
  hint?: string
  error?: boolean
  errorText?: string
  required?: boolean
  id?: string
}>()

const autoId = useId()
const fieldId = computed(() => props.id ?? autoId)
const message = computed(() => (props.error ? props.errorText || props.hint : props.hint))
</script>

<template>
  <div class="flex flex-col gap-1">
    <label v-if="label" :for="fieldId" class="typescale-label-lg text-on-surface-variant">
      {{ label }}<span v-if="required" class="text-error"> *</span>
    </label>
    <slot :id="fieldId" />
    <p
      v-if="message"
      :class="['typescale-body-sm', error ? 'text-error' : 'text-on-surface-variant']"
    >
      {{ message }}
    </p>
  </div>
</template>
