<script setup lang="ts">
import { computed, ref } from 'vue'
import MIcon from './MIcon.vue'
import MIconButton from './MIconButton.vue'

const props = withDefaults(
  defineProps<{
    modelValue?: File | null
    files?: File[]
    multiple?: boolean
    /** 允许的扩展名，如 ['.pdf', '.docx']；为空则不校验类型 */
    accept?: string[]
    /** 最大字节数；0 表示不校验 */
    maxSize?: number
    hint?: string
    disabled?: boolean
  }>(),
  { modelValue: null, files: () => [], multiple: false, accept: () => [], maxSize: 0 },
)

const emit = defineEmits<{
  'update:modelValue': [value: File | null]
  'update:files': [value: File[]]
  error: [message: string]
}>()

const input = ref<HTMLInputElement | null>(null)
const dragging = ref(false)
const message = ref('')

const acceptAttr = computed(() => props.accept.join(','))

function formatSize(bytes: number) {
  if (bytes <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1)
  const value = bytes / 1024 ** i
  return `${value >= 10 || i === 0 ? value.toFixed(0) : value.toFixed(1)} ${units[i]}`
}

function validate(file: File): string {
  if (props.accept.length > 0) {
    const ext = `.${file.name.split('.').pop()?.toLowerCase() ?? ''}`
    if (!props.accept.includes(ext)) return `不支持的文件格式 ${ext}`
  }
  if (props.maxSize > 0 && file.size > props.maxSize) {
    return `文件大小超过上限 ${formatSize(props.maxSize)}`
  }
  return ''
}

function fileKey(file: File) {
  return `${file.name}::${file.size}::${file.lastModified}`
}

function pickList(list: FileList | null | undefined) {
  if (!list || list.length === 0) return
  if (!props.multiple) {
    const file = list[0] ?? null
    if (!file) return
    const problem = validate(file)
    message.value = problem
    if (problem) {
      emit('error', problem)
      return
    }
    emit('update:modelValue', file)
    return
  }

  const next = [...props.files]
  const existingKeys = new Set(next.map(fileKey))
  const errors: string[] = []
  for (const file of Array.from(list)) {
    const problem = validate(file)
    if (problem) {
      errors.push(`${file.name}: ${problem}`)
      continue
    }
    const key = fileKey(file)
    if (!existingKeys.has(key)) {
      existingKeys.add(key)
      next.push(file)
    }
  }
  message.value = errors[0] ?? ''
  if (errors.length > 0) emit('error', errors[0]!)
  emit('update:files', next)
}

function onChange(event: Event) {
  const el = event.target as HTMLInputElement
  pickList(el.files)
  el.value = ''
}

function onDrop(event: DragEvent) {
  dragging.value = false
  if (props.disabled) return
  pickList(event.dataTransfer?.files)
}

function removeAt(index: number) {
  const next = props.files.filter((_, i) => i !== index)
  emit('update:files', next)
}

function clear() {
  message.value = ''
  if (input.value) input.value.value = ''
  if (props.multiple) {
    emit('update:files', [])
  } else {
    emit('update:modelValue', null)
  }
}
</script>

<template>
  <div class="w-full">
    <label
      :class="[
        'flex w-full cursor-pointer flex-col items-center justify-center gap-2 rounded-xl border-2 border-dashed px-6 py-8 text-center transition-colors spring-effects-fast',
        dragging
          ? 'border-primary bg-primary-container/40'
          : 'border-outline-variant bg-surface-container-low hover:border-primary hover:bg-surface-container',
        disabled ? 'cursor-not-allowed opacity-38' : '',
      ]"
      @dragover.prevent="dragging = !disabled"
      @dragleave.prevent="dragging = false"
      @drop.prevent="onDrop"
    >
      <MIcon name="upload_file" :size="32" class="text-primary" />

      <template v-if="!multiple && modelValue">
        <span class="typescale-title-sm text-on-surface">{{ modelValue.name }}</span>
        <span class="typescale-body-sm text-on-surface-variant">{{ formatSize(modelValue.size) }}</span>
      </template>
      <template v-else-if="multiple && files.length > 0">
        <span class="typescale-title-sm text-on-surface">已选择 {{ files.length }} 个文件（可继续点击或拖拽添加）</span>
        <span v-if="hint" class="typescale-body-sm text-on-surface-variant">{{ hint }}</span>
      </template>
      <template v-else>
        <span class="typescale-title-sm text-on-surface">
          {{ multiple ? '点击选择一个或多个文件，或拖拽到这里' : '点击选择文件，或拖拽到这里' }}
        </span>
        <span v-if="hint" class="typescale-body-sm text-on-surface-variant">{{ hint }}</span>
      </template>

      <input
        ref="input"
        type="file"
        class="sr-only"
        :accept="acceptAttr"
        :multiple="multiple"
        :disabled="disabled"
        @change="onChange"
      />
    </label>

    <ul
      v-if="multiple && files.length > 0"
      class="mt-2.5 max-h-40 space-y-1.5 overflow-y-auto overscroll-contain pr-1"
    >
      <li
        v-for="(item, idx) in files"
        :key="fileKey(item)"
        class="flex items-center justify-between gap-2 rounded-xl bg-surface-container-low px-3 py-1.5"
      >
        <span class="min-w-0 flex-1 truncate typescale-body-sm text-on-surface">
          {{ item.name }}
        </span>
        <span class="shrink-0 typescale-label-sm tabular-nums text-on-surface-variant">
          {{ formatSize(item.size) }}
        </span>
        <MIconButton
          icon="close"
          size="xs"
          aria-label="移除该文件"
          :disabled="disabled"
          @click="removeAt(idx)"
        />
      </li>
    </ul>

    <div
      v-if="(!multiple && modelValue) || (multiple && files.length > 0) || message"
      class="mt-2 flex items-center justify-between gap-2"
    >
      <p :class="['typescale-body-sm', message ? 'text-error' : 'text-on-surface-variant']">
        {{ message || (multiple ? `共 ${files.length} 个文件` : '已选择文件') }}
      </p>
      <MIconButton icon="close" size="xs" aria-label="清除所选文件" @click="clear" />
    </div>
  </div>
</template>
