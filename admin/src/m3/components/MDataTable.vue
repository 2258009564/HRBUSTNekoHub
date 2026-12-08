<script setup lang="ts">
import { computed } from 'vue'
import type { MDataTableColumn } from '../types'
import MCheckbox from './MCheckbox.vue'
import MEmptyState from './MEmptyState.vue'
import MIcon from './MIcon.vue'
import MSkeleton from './MSkeleton.vue'

const props = withDefaults(
  defineProps<{
    rows: Record<string, any>[]
    columns: MDataTableColumn[]
    rowKey?: string
    loading?: boolean
    selectable?: boolean
    selected?: (string | number)[]
    sortBy?: string
    sortOrder?: 'asc' | 'desc'
    density?: 'default' | 'compact'
    emptyTitle?: string
    emptyDescription?: string
    ariaLabel?: string
  }>(),
  {
    rowKey: 'id',
    loading: false,
    selectable: false,
    selected: () => [],
    density: 'default',
    emptyTitle: '暂无数据',
  },
)

const emit = defineEmits<{
  'update:selected': [value: (string | number)[]]
  sort: [payload: { key: string; order: 'asc' | 'desc' }]
  'row-click': [row: Record<string, any>]
}>()

const keys = computed(() => props.rows.map((row) => row[props.rowKey] as string | number))
const allSelected = computed(() => keys.value.length > 0 && keys.value.every((key) => props.selected.includes(key)))
const someSelected = computed(() => !allSelected.value && keys.value.some((key) => props.selected.includes(key)))

const cellPadding = computed(() => (props.density === 'compact' ? 'px-2.5 py-2 sm:px-3' : 'px-3 py-2.5 sm:px-4 sm:py-3'))

function toggleAll() {
  emit('update:selected', allSelected.value ? [] : [...keys.value])
}

function toggleRow(key: string | number) {
  emit(
    'update:selected',
    props.selected.includes(key) ? props.selected.filter((item) => item !== key) : [...props.selected, key],
  )
}

function toggleSort(column: MDataTableColumn) {
  if (!column.sortable) return
  const order = props.sortBy === column.key && props.sortOrder === 'asc' ? 'desc' : 'asc'
  emit('sort', { key: column.key, order })
}

function alignClass(align?: 'start' | 'end' | 'center') {
  if (align === 'end') return 'text-right'
  if (align === 'center') return 'text-center'
  return 'text-left'
}

function ariaSort(column: MDataTableColumn) {
  if (!column.sortable) return undefined
  if (props.sortBy !== column.key) return 'none'
  return props.sortOrder === 'asc' ? 'ascending' : 'descending'
}
</script>

<template>
  <div class="w-full overflow-hidden rounded-xl bg-surface-container-low">
    <div
      tabindex="0"
      role="region"
      :aria-label="ariaLabel || '数据表格'"
      class="w-full overflow-x-auto overscroll-x-contain"
    >
      <table :aria-label="ariaLabel" class="w-full border-collapse">
        <thead>
          <tr class="border-b border-outline-variant/60">
            <th v-if="selectable" scope="col" :class="['w-12', cellPadding]">
              <MCheckbox
                :model-value="allSelected"
                :indeterminate="someSelected"
                aria-label="全选"
                @update:model-value="toggleAll"
              />
            </th>
            <th
              v-for="column in columns"
              :key="column.key"
              scope="col"
              :aria-sort="ariaSort(column)"
              :style="column.width ? { width: column.width } : undefined"
              :class="[cellPadding, alignClass(column.align), 'whitespace-nowrap typescale-title-sm text-on-surface-variant']"
            >
              <button
                v-if="column.sortable"
                type="button"
                :class="[
                  'inline-flex items-center gap-1 rounded-xs hover:text-on-surface',
                  sortBy === column.key ? 'text-primary' : '',
                ]"
                @click="toggleSort(column)"
              >
                <span>{{ column.label }}</span>
                <MIcon
                  :name="sortBy === column.key ? (sortOrder === 'asc' ? 'arrow_upward' : 'arrow_downward') : 'unfold_more'"
                  :size="18"
                />
              </button>
              <span v-else>{{ column.label }}</span>
            </th>
            <th v-if="$slots['row-actions']" scope="col" :class="[cellPadding, 'text-right']">
              <span class="sr-only">操作</span>
            </th>
          </tr>
        </thead>

        <tbody v-if="loading" class="divide-y divide-outline-variant/40">
          <tr v-for="index in 5" :key="index">
            <td v-if="selectable" :class="cellPadding" />
            <td v-for="column in columns" :key="column.key" :class="cellPadding">
              <MSkeleton variant="text" />
            </td>
            <td v-if="$slots['row-actions']" :class="cellPadding" />
          </tr>
        </tbody>

        <tbody v-else class="divide-y divide-outline-variant/40">
          <tr
            v-for="row in rows"
            :key="String(row[rowKey])"
            :class="[
              'transition-colors spring-effects-fast hover:bg-on-surface/4',
              selected.includes(row[rowKey]) ? 'bg-secondary-container/40' : '',
            ]"
            @click="emit('row-click', row)"
          >
            <td v-if="selectable" :class="cellPadding" @click.stop>
              <MCheckbox
                :model-value="selected.includes(row[rowKey])"
                :aria-label="`选择第 ${String(row[rowKey])} 行`"
                @update:model-value="toggleRow(row[rowKey])"
              />
            </td>

            <td
              v-for="column in columns"
              :key="column.key"
              :class="[cellPadding, alignClass(column.align), 'typescale-body-md text-on-surface', column.class]"
            >
              <slot :name="`cell-${column.key}`" :row="row" :value="row[column.key]">
                {{ row[column.key] }}
              </slot>
            </td>

            <td v-if="$slots['row-actions']" :class="[cellPadding, 'text-right']" @click.stop>
              <slot name="row-actions" :row="row" />
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <MEmptyState
      v-if="!loading && rows.length === 0"
      icon="table_rows"
      :title="emptyTitle"
      :description="emptyDescription"
    >
      <template v-if="$slots.empty" #actions>
        <slot name="empty" />
      </template>
    </MEmptyState>
  </div>
</template>
