<script setup lang="ts">
import { computed, ref } from 'vue'
import { MButton, MCheckbox, MChip, MIcon } from '../m3'
import type { Major } from '../types'
import { studentSelectableMajors } from '../utils/catalog'

const props = withDefaults(
  defineProps<{
    majors: Major[]
    modelValue: number[]
    lockedMajorIds?: number[]
    primaryCollege?: string
  }>(),
  { lockedMajorIds: () => [], primaryCollege: '' },
)

const emit = defineEmits<{
  'update:modelValue': [value: number[]]
}>()

const filterQuery = ref('')

const selectableMajors = computed(() => studentSelectableMajors(props.majors))
const lockedSet = computed(() => new Set(props.lockedMajorIds))
const selectedSet = computed(() => new Set([...props.lockedMajorIds, ...props.modelValue]))
const majorMap = computed(() => new Map(props.majors.map((m) => [m.id, m])))

const selectedMajorObjects = computed(() =>
  Array.from(selectedSet.value)
    .map((id) => majorMap.value.get(id))
    .filter((m): m is Major => Boolean(m)),
)

const filteredGroups = computed(() => {
  const q = filterQuery.value.trim().toLowerCase()
  const map = new Map<string, Major[]>()
  for (const major of selectableMajors.value) {
    if (q) {
      const hitCollege = major.college.toLowerCase().includes(q)
      const hitName = major.name.toLowerCase().includes(q)
      if (!hitCollege && !hitName) continue
    }
    const list = map.get(major.college) ?? []
    list.push(major)
    map.set(major.college, list)
  }
  return Array.from(map.entries()).map(([college, list]) => ({ college, majors: list }))
})

function toggleMajor(id: number, checked: boolean) {
  if (lockedSet.value.has(id)) return
  const next = new Set(props.modelValue)
  if (checked) next.add(id)
  else next.delete(id)
  emit('update:modelValue', Array.from(next))
}

function selectCollegeMajors(college: string) {
  const next = new Set(props.modelValue)
  for (const m of selectableMajors.value) {
    if (m.college === college && !lockedSet.value.has(m.id)) {
      next.add(m.id)
    }
  }
  emit('update:modelValue', Array.from(next))
}

function clearExtra() {
  emit('update:modelValue', [])
}
</script>

<template>
  <div class="space-y-3 rounded-xl border border-outline-variant/60 bg-surface-container-low p-3.5">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <span class="typescale-label-lg text-on-surface">
        已选适用专业（{{ selectedMajorObjects.length }} 个）
      </span>
      <div class="flex flex-wrap items-center gap-1.5">
        <MButton
          v-if="primaryCollege"
          type="button"
          variant="tonal"
          size="xs"
          @click="selectCollegeMajors(primaryCollege)"
        >
          全选{{ primaryCollege }}
        </MButton>
        <MButton
          v-if="modelValue.length > 0"
          type="button"
          variant="text"
          size="xs"
          @click="clearExtra"
        >
          清空额外专业
        </MButton>
      </div>
    </div>

    <div v-if="selectedMajorObjects.length > 0" class="flex flex-wrap gap-1.5">
      <MChip
        v-for="m in selectedMajorObjects"
        :key="m.id"
        variant="input"
        :label="lockedSet.has(m.id) ? `${m.name}（主专业）` : m.name"
        :selected="true"
        :removable="!lockedSet.has(m.id)"
        @remove="toggleMajor(m.id, false)"
      />
    </div>

    <div
      class="flex h-9 cursor-text items-center gap-2 rounded-full border border-outline-variant/70 bg-surface px-3 transition-colors focus-within:border-primary"
      @click="($event.currentTarget as HTMLElement).querySelector('input')?.focus()"
    >
      <MIcon name="search" :size="16" class="shrink-0 select-none text-on-surface-variant" />
      <input
        v-model="filterQuery"
        type="search"
        placeholder="搜索学院或专业名称快速勾选..."
        aria-label="筛选共享专业"
        autocorrect="off"
        autocapitalize="none"
        spellcheck="false"
        class="min-w-0 flex-1 bg-transparent typescale-body-sm text-on-surface outline-none placeholder:select-none placeholder:text-on-surface-variant/65"
      />
      <button
        v-if="filterQuery"
        type="button"
        aria-label="清空筛选"
        class="inline-flex h-5 w-5 cursor-pointer items-center justify-center rounded-full text-on-surface-variant hover:bg-on-surface/10"
        @click="filterQuery = ''"
      >
        <MIcon name="close" :size="14" />
      </button>
    </div>

    <div class="max-h-52 space-y-3 overflow-y-auto overscroll-contain pr-1">
      <p
        v-if="filteredGroups.length === 0"
        class="py-4 text-center typescale-body-sm text-on-surface-variant"
      >
        没有匹配的学院或专业
      </p>

      <fieldset
        v-for="group in filteredGroups"
        :key="group.college"
        class="space-y-1.5 border-0 p-0"
      >
        <legend class="flex w-full items-center justify-between gap-2 pb-1 typescale-label-md text-on-surface-variant">
          <span class="font-medium">{{ group.college }}</span>
          <button
            type="button"
            class="cursor-pointer rounded-full px-2 py-0.5 typescale-label-sm text-primary transition-colors hover:bg-primary/10"
            @click="selectCollegeMajors(group.college)"
          >
            全选本院
          </button>
        </legend>

        <div class="grid grid-cols-1 gap-1 sm:grid-cols-2">
          <div
            v-for="major in group.majors"
            :key="major.id"
            class="rounded-lg px-2 py-1 transition-colors hover:bg-on-surface/5"
          >
            <MCheckbox
              :model-value="selectedSet.has(major.id)"
              :disabled="lockedSet.has(major.id)"
              @update:model-value="toggleMajor(major.id, $event)"
            >
              <span class="typescale-body-sm text-on-surface">
                {{ major.name }}
                <span v-if="lockedSet.has(major.id)" class="typescale-label-sm text-primary">（当前主专业）</span>
              </span>
            </MCheckbox>
          </div>
        </div>
      </fieldset>
    </div>
  </div>
</template>
