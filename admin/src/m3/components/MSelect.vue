<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, useId, watch } from 'vue'
import { useDismiss } from '../composables/useDismiss'
import { useBackHandler } from '../composables/useBackHandler'
import type { MSelectOption } from '../types'
import MIcon from './MIcon.vue'
import MLoadingIndicator from './MLoadingIndicator.vue'

/**
 * M3 下拉选择：外置标签 + Teleport 浮层 listbox（避免弹窗/卡片裁剪），
 * 支持可选搜索过滤（本地或远程）、键盘导航与无障碍语义。
 */
const props = withDefaults(
  defineProps<{
    modelValue: string | number | null | undefined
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
    searchable?: boolean
    searchPlaceholder?: string
    remoteSearch?: boolean
    searchLoading?: boolean
    id?: string
    name?: string
  }>(),
  {
    placeholder: '请选择',
    emptyText: '暂无可选项',
    searchable: false,
    searchPlaceholder: '搜索选项...',
    remoteSearch: false,
    searchLoading: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string | number]
  clear: []
  search: [query: string]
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
const searchInputRef = ref<HTMLInputElement | null>(null)
const open = ref(false)
const activeIndex = ref(-1)
const searchQuery = ref('')
const isComposing = ref(false)

const menuStyle = ref<Record<string, string>>({})

const hasEmptyModelValue = computed(
  () => props.modelValue === null || props.modelValue === undefined || props.modelValue === '' || props.modelValue === 0,
)

const selected = computed(() => {
  if (hasEmptyModelValue.value) return undefined
  return props.options.find((option) => option.value === props.modelValue)
})
const hasValue = computed(() => !!selected.value)

const displayedOptions = computed(() => {
  if (!props.searchable || props.remoteSearch) return props.options
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return props.options
  return props.options.filter(
    (opt) =>
      opt.label.toLowerCase().includes(q) ||
      (opt.hint && opt.hint.toLowerCase().includes(q)),
  )
})

const enabledIndexes = computed(() =>
  displayedOptions.value
    .map((option, index) => (option.disabled ? -1 : index))
    .filter((index) => index >= 0),
)

function updatePosition() {
  const el = triggerRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  const viewportHeight = window.innerHeight
  const spaceBelow = viewportHeight - rect.bottom - 12
  const spaceAbove = rect.top - 12
  const openUpward = spaceBelow < 220 && spaceAbove > spaceBelow
  const maxHeight = Math.max(150, Math.min(320, openUpward ? spaceAbove : spaceBelow))

  menuStyle.value = openUpward
    ? {
        position: 'fixed',
        inset: 'auto',
        margin: '0',
        padding: '0',
        left: `${rect.left}px`,
        bottom: `${viewportHeight - rect.top + 4}px`,
        width: `${rect.width}px`,
        maxHeight: `${maxHeight}px`,
        transformOrigin: 'bottom center',
      }
    : {
        position: 'fixed',
        inset: 'auto',
        margin: '0',
        padding: '0',
        left: `${rect.left}px`,
        top: `${rect.bottom + 4}px`,
        width: `${rect.width}px`,
        maxHeight: `${maxHeight}px`,
        transformOrigin: 'top center',
      }
}

function onMenuEnter(el: Element) {
  const node = el as HTMLElement & { showPopover?: () => void }
  if (typeof node.showPopover === 'function') {
    try {
      if (!node.matches(':popover-open')) {
        node.showPopover()
      }
    } catch {
      // 忽略已打开或不支持的环境异常
    }
  }
  updatePosition()
}

function onMenuAfterLeave(el: Element) {
  const node = el as HTMLElement & { hidePopover?: () => void }
  if (typeof node.hidePopover === 'function') {
    try {
      if (node.matches(':popover-open')) {
        node.hidePopover()
      }
    } catch {
      // 忽略已关闭或不支持的环境异常
    }
  }
}

async function openList() {
  if (props.disabled) return
  searchQuery.value = ''
  if (props.remoteSearch) {
    emit('search', '')
  }
  updatePosition()
  open.value = true
  const selectedIndex = hasEmptyModelValue.value
    ? -1
    : displayedOptions.value.findIndex((option) => option.value === props.modelValue)
  // 未选择值时不默认高亮列表第一项，避免视觉误导为已选中
  activeIndex.value =
    selectedIndex >= 0 && !displayedOptions.value[selectedIndex]?.disabled ? selectedIndex : -1
  await nextTick()
  updatePosition()
  if (props.searchable) {
    searchInputRef.value?.focus()
  }
}

function closeList(restoreFocus = false) {
  open.value = false
  if (restoreFocus) {
    nextTick(() => triggerRef.value?.focus())
  }
}

function toggle() {
  open.value ? closeList() : openList()
}

function select(option: MSelectOption) {
  if (option.disabled) return
  emit('update:modelValue', option.value)
  closeList(true)
}

function clearSelection() {
  emit('update:modelValue', '')
  emit('clear')
}

function move(step: number) {
  if (enabledIndexes.value.length === 0) return
  if (activeIndex.value < 0) {
    activeIndex.value =
      step > 0 ? (enabledIndexes.value[0] ?? -1) : (enabledIndexes.value[enabledIndexes.value.length - 1] ?? -1)
    return
  }
  const current = enabledIndexes.value.indexOf(activeIndex.value)
  const next = (current + step + enabledIndexes.value.length) % enabledIndexes.value.length
  activeIndex.value = enabledIndexes.value[next] ?? -1
}

function onSearchInput(event: Event) {
  const val = (event.target as HTMLInputElement).value
  searchQuery.value = val
  activeIndex.value = -1
  if (props.remoteSearch) {
    emit('search', val)
  }
}

function clearSearch() {
  searchQuery.value = ''
  activeIndex.value = -1
  if (props.remoteSearch) {
    emit('search', '')
  }
  searchInputRef.value?.focus()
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
  if (isComposing.value) return
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    move(1)
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    move(-1)
  } else if (event.key === 'Home' && event.target !== searchInputRef.value) {
    event.preventDefault()
    activeIndex.value = enabledIndexes.value[0] ?? -1
  } else if (event.key === 'End' && event.target !== searchInputRef.value) {
    event.preventDefault()
    activeIndex.value = enabledIndexes.value[enabledIndexes.value.length - 1] ?? -1
  } else if (event.key === 'Enter' || (event.key === ' ' && event.target !== searchInputRef.value)) {
    const option = displayedOptions.value[activeIndex.value]
    if (option) {
      event.preventDefault()
      select(option)
    }
  } else if (event.key === 'Escape') {
    event.preventDefault()
    event.stopPropagation()
    closeList(true)
  } else if (event.key === 'Tab') {
    closeList()
  }
}

function onViewportChange(event: Event) {
  if (!open.value) return
  if (event.type === 'scroll' && list.value?.contains(event.target as Node)) return
  updatePosition()
}

useDismiss({ active: open, containers: [root, list], onDismiss: () => closeList() })
useBackHandler({ active: open, onBack: () => closeList() })

let ancestorPopover: HTMLElement | null = null

function onAncestorBeforeToggle(event: Event) {
  if ((event as ToggleEvent).newState === 'closed' && open.value) {
    closeList()
  }
}

watch(open, (isOpen) => {
  if (isOpen) {
    window.addEventListener('resize', onViewportChange)
    window.addEventListener('scroll', onViewportChange, true)
    ancestorPopover = root.value?.closest<HTMLElement>('[popover]') ?? null
    ancestorPopover?.addEventListener('beforetoggle', onAncestorBeforeToggle)
  } else {
    window.removeEventListener('resize', onViewportChange)
    window.removeEventListener('scroll', onViewportChange, true)
    ancestorPopover?.removeEventListener('beforetoggle', onAncestorBeforeToggle)
    ancestorPopover = null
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
  ancestorPopover?.removeEventListener('beforetoggle', onAncestorBeforeToggle)
  ancestorPopover = null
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

    <Transition
      enter-active-class="transition-[transform,opacity] spring-effects-fast"
      enter-from-class="scale-95 opacity-0"
      enter-to-class="scale-100 opacity-100"
      leave-active-class="transition-[transform,opacity] spring-effects-fast"
      leave-from-class="scale-100 opacity-100"
      leave-to-class="scale-95 opacity-0"
      @enter="onMenuEnter"
      @after-leave="onMenuAfterLeave"
    >
      <div
        v-if="open"
        ref="list"
        popover="manual"
        :style="menuStyle"
        class="z-[70] flex flex-col overflow-hidden rounded-lg border border-outline-variant/60 bg-surface-container shadow-lg outline-none"
        @keydown="onListKeyDown"
      >
        <div
          v-if="searchable"
          class="flex shrink-0 cursor-text items-center gap-2 border-b border-outline-variant/50 bg-surface-container-low px-3 py-2"
          @click="searchInputRef?.focus()"
        >
          <MIcon name="search" :size="18" class="shrink-0 select-none text-on-surface-variant" />
          <input
            ref="searchInputRef"
            :value="searchQuery"
            type="search"
            :placeholder="searchPlaceholder"
            :aria-label="searchPlaceholder"
            autocorrect="off"
            autocapitalize="none"
            spellcheck="false"
            class="min-w-0 flex-1 bg-transparent typescale-body-sm text-on-surface outline-none placeholder:select-none placeholder:text-on-surface-variant/65"
            @input="onSearchInput"
            @compositionstart="isComposing = true"
            @compositionend="isComposing = false"
          />
          <MLoadingIndicator
            v-if="searchLoading"
            :size="18"
            color="current"
            class="text-on-surface-variant"
          />
          <button
            v-else-if="searchQuery"
            type="button"
            aria-label="清空选项搜索"
            class="inline-flex h-5 w-5 shrink-0 cursor-pointer items-center justify-center rounded-full text-on-surface-variant hover:bg-on-surface/10"
            @click.stop="clearSearch"
          >
            <MIcon name="close" :size="14" />
          </button>
        </div>

        <ul
          :id="listboxId"
          role="listbox"
          :aria-labelledby="label ? labelId : triggerId"
          tabindex="-1"
          class="min-h-0 flex-1 overflow-y-auto overscroll-contain py-1.5 outline-none"
        >
          <li
            v-if="displayedOptions.length === 0"
            role="presentation"
            class="px-3.5 py-2.5 text-center typescale-body-sm text-on-surface-variant"
          >
            {{ searchQuery.trim() ? '没有匹配的选项' : emptyText }}
          </li>

          <li
            v-for="(option, index) in displayedOptions"
            v-else
            :key="String(option.value)"
            :data-index="index"
            role="option"
            :aria-selected="!hasEmptyModelValue && option.value === modelValue"
            :aria-disabled="option.disabled || undefined"
            :class="[
              'flex items-center gap-2.5 px-3.5 py-2 typescale-body-md select-none',
              option.disabled
                ? 'cursor-not-allowed text-on-surface/38'
                : !hasEmptyModelValue && option.value === modelValue
                  ? 'cursor-pointer bg-secondary-container font-medium text-on-secondary-container'
                  : index === activeIndex
                    ? 'cursor-pointer bg-on-surface/8 text-on-surface'
                    : 'cursor-pointer text-on-surface hover:bg-on-surface/8',
            ]"
            @click="select(option)"
            @mouseenter="activeIndex = option.disabled ? activeIndex : index"
          >
            <span class="min-w-0 flex-1 truncate">
              {{ option.label }}
            </span>
            <span
              v-if="option.hint"
              class="shrink-0 typescale-label-sm text-on-surface-variant"
            >
              {{ option.hint }}
            </span>
            <MIcon
              v-if="!hasEmptyModelValue && option.value === modelValue"
              name="check"
              :size="18"
              class="shrink-0"
            />
          </li>
        </ul>
      </div>
    </Transition>

    <p
      v-if="supportText"
      :id="supportId"
      :class="['px-1 typescale-body-sm', error ? 'text-error' : 'text-on-surface-variant']"
    >
      {{ supportText }}
    </p>
  </div>
</template>
