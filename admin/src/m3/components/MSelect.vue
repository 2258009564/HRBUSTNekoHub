<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, useId, watch } from 'vue'
import { useDismiss } from '../composables/useDismiss'
import type { MSelectOption } from '../types'
import MIcon from './MIcon.vue'

/**
 * M3 下拉选择：外置标签 + Teleport 浮层 listbox（避免弹窗/卡片裁剪），支持键盘与无障碍语义。
 */
const props = withDefaults(
  defineProps<{
    modelValue: string | number | null
    options: MSelectOption[]
    label?: string
    placeholder?: string
    emptyText?: string
    supportingText?: string
    error?: boolean
    errorText?: string
    disabled?: boolean
    required?: boolean
    clearable?: boolean
    id?: string
    name?: string
  }>(),
  { placeholder: '请选择', emptyText: '暂无可选项' },
)

const emit = defineEmits<{
  'update:modelValue': [value: string | number]
  clear: []
}>()

const autoId = useId()
const triggerId = computed(() => props.id ?? autoId)
const labelId = computed(() => `${triggerId.value}-label`)
const valueId = computed(() => `${triggerId.value}-value`)
const listboxId = computed(() => `${triggerId.value}-listbox`)
const supportId = computed(() => `${triggerId.value}-support`)
const supportText = computed(() =>
  props.error ? props.errorText || props.supportingText : props.supportingText,
)

const root = ref<HTMLElement | null>(null)
const triggerRef = ref<HTMLElement | null>(null)
const list = ref<HTMLElement | null>(null)
const open = ref(false)
const activeIndex = ref(-1)

const menuStyle = ref<Record<string, string>>({})

const selected = computed(() => props.options.find((option) => option.value === props.modelValue))
const hasValue = computed(() => !!selected.value)
const enabledIndexes = computed(() =>
  props.options.map((option, index) => (option.disabled ? -1 : index)).filter((index) => index >= 0),
)

function updatePosition() {
  const el = triggerRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  const viewportHeight = window.innerHeight
  const spaceBelow = viewportHeight - rect.bottom - 12
  const spaceAbove = rect.top - 12
  const openUpward = spaceBelow < 180 && spaceAbove > spaceBelow
  const maxHeight = Math.max(120, Math.min(288, openUpward ? spaceAbove : spaceBelow))

  menuStyle.value = openUpward
    ? {
        position: 'fixed',
        left: `${rect.left}px`,
        bottom: `${viewportHeight - rect.top + 4}px`,
        width: `${rect.width}px`,
        maxHeight: `${maxHeight}px`,
        transformOrigin: 'bottom center',
      }
    : {
        position: 'fixed',
        left: `${rect.left}px`,
        top: `${rect.bottom + 4}px`,
        width: `${rect.width}px`,
        maxHeight: `${maxHeight}px`,
        transformOrigin: 'top center',
      }
}

async function openList() {
  if (props.disabled) return
  updatePosition()
  open.value = true
  const selectedIndex = props.options.findIndex((option) => option.value === props.modelValue)
  activeIndex.value =
    selectedIndex >= 0 && !props.options[selectedIndex]?.disabled
      ? selectedIndex
      : (enabledIndexes.value[0] ?? -1)
  await nextTick()
  updatePosition()
}

function closeList() {
  open.value = false
}

function toggle() {
  open.value ? closeList() : openList()
}

function select(option: MSelectOption) {
  if (option.disabled) return
  emit('update:modelValue', option.value)
  closeList()
}

function clearSelection() {
  emit('update:modelValue', '')
  emit('clear')
}

function move(step: number) {
  if (enabledIndexes.value.length === 0) return
  const current = enabledIndexes.value.indexOf(activeIndex.value)
  const next = (current + step + enabledIndexes.value.length) % enabledIndexes.value.length
  activeIndex.value = enabledIndexes.value[next] ?? -1
}

function onTriggerKeyDown(event: KeyboardEvent) {
  if (['Enter', ' ', 'ArrowDown', 'ArrowUp'].includes(event.key)) {
    event.preventDefault()
    if (open.value) {
      move(event.key === 'ArrowUp' ? -1 : 1)
    } else {
      openList()
    }
  }
}

function onListKeyDown(event: KeyboardEvent) {
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    move(1)
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    move(-1)
  } else if (event.key === 'Home') {
    event.preventDefault()
    activeIndex.value = enabledIndexes.value[0] ?? -1
  } else if (event.key === 'End') {
    event.preventDefault()
    activeIndex.value = enabledIndexes.value[enabledIndexes.value.length - 1] ?? -1
  } else if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault()
    const option = props.options[activeIndex.value]
    if (option) select(option)
  } else if (event.key === 'Tab') {
    closeList()
  }
}

function onViewportChange(event: Event) {
  if (!open.value) return
  if (event.type === 'scroll' && list.value?.contains(event.target as Node)) return
  updatePosition()
}

useDismiss({ active: open, containers: [root, list], onDismiss: closeList })

watch(open, (isOpen) => {
  if (isOpen) {
    window.addEventListener('resize', onViewportChange)
    window.addEventListener('scroll', onViewportChange, true)
  } else {
    window.removeEventListener('resize', onViewportChange)
    window.removeEventListener('scroll', onViewportChange, true)
  }
})

watch(activeIndex, async (index) => {
  if (!open.value || index < 0) return
  await nextTick()
  list.value?.querySelector<HTMLElement>(`[data-index="${index}"]`)?.scrollIntoView({ block: 'nearest' })
})

onUnmounted(() => {
  window.removeEventListener('resize', onViewportChange)
  window.removeEventListener('scroll', onViewportChange, true)
})
</script>

<template>
  <div ref="root" class="flex w-full flex-col gap-1.5">
    <label
      v-if="label"
      :id="labelId"
      :for="triggerId"
      class="typescale-label-lg text-on-surface"
    >
      {{ label }}<span v-if="required" aria-hidden="true" class="text-error"> *</span>
    </label>

    <div class="relative flex w-full items-center">
      <button
        :id="triggerId"
        ref="triggerRef"
        type="button"
        role="combobox"
        :name="name"
        :aria-labelledby="label ? `${labelId} ${valueId}` : undefined"
        :aria-expanded="open"
        :aria-controls="listboxId"
        aria-haspopup="listbox"
        :aria-invalid="error || undefined"
        :aria-describedby="supportText ? supportId : undefined"
        :disabled="disabled"
        :class="[
          'flex min-h-12 w-full items-center gap-2 rounded-lg border py-2 pl-3.5 text-left transition-[border-color,box-shadow] spring-effects-fast',
          clearable && hasValue && !disabled ? 'pr-16' : 'pr-3',
          error
            ? 'border-error shadow-[inset_0_0_0_1px_var(--md-sys-color-error)]'
            : open
              ? 'border-primary shadow-[inset_0_0_0_1px_var(--md-sys-color-primary)]'
              : 'border-outline hover:border-on-surface-variant focus-visible:border-primary focus-visible:shadow-[inset_0_0_0_1px_var(--md-sys-color-primary)]',
          disabled ? 'cursor-not-allowed opacity-38' : 'cursor-pointer',
        ]"
        @click="toggle"
        @keydown="onTriggerKeyDown"
      >
        <span
          :id="valueId"
          :class="[
            'min-w-0 flex-1 truncate typescale-body-md',
            hasValue ? 'text-on-surface' : 'text-on-surface-variant/65',
          ]"
        >
          {{ selected?.label ?? placeholder }}
        </span>
        <MIcon
          name="arrow_drop_down"
          :size="22"
          :class="['shrink-0 text-on-surface-variant transition-transform spring-spatial-fast', open ? 'rotate-180' : '']"
        />
      </button>

      <button
        v-if="clearable && hasValue && !disabled"
        type="button"
        aria-label="清除选择"
        class="absolute right-9 inline-flex h-6 w-6 cursor-pointer items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-on-surface/10"
        @click.stop="clearSelection"
      >
        <MIcon name="close" :size="16" />
      </button>
    </div>

    <Teleport to="body">
      <Transition
        enter-active-class="transition-[transform,opacity] spring-effects-fast"
        enter-from-class="scale-95 opacity-0"
        enter-to-class="scale-100 opacity-100"
        leave-active-class="transition-[transform,opacity] spring-effects-fast"
        leave-from-class="scale-100 opacity-100"
        leave-to-class="scale-95 opacity-0"
      >
        <ul
          v-if="open"
          :id="listboxId"
          ref="list"
          role="listbox"
          :aria-labelledby="label ? labelId : triggerId"
          tabindex="-1"
          :style="menuStyle"
          class="z-[70] overflow-y-auto overscroll-contain rounded-lg border border-outline-variant/60 bg-surface-container py-1.5 shadow-lg outline-none"
          @keydown="onListKeyDown"
        >
          <li
            v-if="options.length === 0"
            role="presentation"
            class="px-3.5 py-2.5 text-center typescale-body-sm text-on-surface-variant"
          >
            {{ emptyText }}
          </li>

          <li
            v-for="(option, index) in options"
            v-else
            :key="String(option.value)"
            :data-index="index"
            role="option"
            :aria-selected="option.value === modelValue"
            :aria-disabled="option.disabled || undefined"
            :class="[
              'flex items-center gap-2.5 px-3.5 py-2 typescale-body-md select-none',
              option.disabled
                ? 'cursor-not-allowed text-on-surface/38'
                : option.value === modelValue
                  ? 'cursor-pointer bg-secondary-container font-medium text-on-secondary-container'
                  : index === activeIndex
                    ? 'cursor-pointer bg-on-surface/8 text-on-surface'
                    : 'cursor-pointer text-on-surface hover:bg-on-surface/8',
            ]"
            @click="select(option)"
            @mouseenter="activeIndex = option.disabled ? activeIndex : index"
          >
            <span class="min-w-0 flex-1 truncate">{{ option.label }}</span>
            <MIcon v-if="option.value === modelValue" name="check" :size="18" class="shrink-0" />
          </li>
        </ul>
      </Transition>
    </Teleport>

    <p
      v-if="supportText"
      :id="supportId"
      :class="['px-1 typescale-body-sm', error ? 'text-error' : 'text-on-surface-variant']"
    >
      {{ supportText }}
    </p>
  </div>
</template>
