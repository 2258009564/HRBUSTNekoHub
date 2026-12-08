<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { apiRequest } from '../api/client'
import { MBanner, MButton, MDialog, MLoadingIndicator, MSegmentedButton, MTag, useSnackbar } from '../m3'
import type { Course, Major } from '../types'
import { filterMajorsByCollege, formatCourseShareLabel } from '../utils/catalog'
import MajorMultiPicker from './MajorMultiPicker.vue'

const props = defineProps<{
  open: boolean
  courseName: string
  courseId?: number
  anchorMajorId?: number
  majors: Major[]
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  updated: []
}>()

const snackbar = useSnackbar()

type ScopeMode = 'major' | 'college' | 'shared' | 'all'

const loading = ref(false)
const saving = ref(false)
const error = ref('')
const currentCourse = ref<Course | null>(null)
const scopeMode = ref<ScopeMode>('shared')
const selectedMajorIds = ref<number[]>([])

const anchorMajor = computed(() =>
  props.majors.find((m) => m.id === (currentCourse.value?.major_id ?? props.anchorMajorId)) ?? null,
)
const anchorCollegeMajors = computed(() =>
  anchorMajor.value && anchorMajor.value.code !== 'GENERAL'
    ? filterMajorsByCollege(props.majors, anchorMajor.value.college).filter((m) => m.code !== 'GENERAL')
    : [],
)

const scopeItems = computed(() => [
  { value: 'shared', label: '指定多个专业' },
  {
    value: 'college',
    label: anchorCollegeMajors.value.length > 1 ? `同学院 (${anchorCollegeMajors.value.length})` : '同学院全部专业',
    disabled: anchorCollegeMajors.value.length <= 1,
  },
  { value: 'all', label: '全校通用' },
])

const lockedIds = computed(() => {
  const existing = currentCourse.value?.shared_major_ids ?? []
  const merged = new Set<number>(existing)
  if (props.anchorMajorId) merged.add(props.anchorMajorId)
  return Array.from(merged)
})

async function loadCourseMeta() {
  if (!props.open || !props.courseName.trim()) return
  loading.value = true
  error.value = ''
  try {
    const params = new URLSearchParams({
      scope: 'all',
      include_materials: '1',
      q: props.courseName.trim(),
    })
    const res = await apiRequest<{ items: Course[] }>(`/api/courses?${params.toString()}`)
    const norm = props.courseName.trim().toLowerCase()
    const matched =
      res.items.find((c) => c.id === props.courseId) ??
      res.items.find((c) => c.name.trim().toLowerCase() === norm) ??
      null
    currentCourse.value = matched
    selectedMajorIds.value = []
    if (matched?.share_scope === 'all') {
      scopeMode.value = 'all'
    } else {
      scopeMode.value = 'shared'
    }
  } catch (e) {
    error.value = (e as Error).message || '获取课程共享状态失败'
  } finally {
    loading.value = false
  }
}

watch(
  () => props.open,
  (open) => {
    if (open) loadCourseMeta()
  },
)

async function saveSharing() {
  if (!props.courseName.trim() || saving.value) return
  saving.value = true
  error.value = ''
  try {
    let payload: Record<string, unknown>
    if (scopeMode.value === 'all') {
      payload = {
        course_id: currentCourse.value?.id || props.courseId || undefined,
        course_name: props.courseName.trim(),
        anchor_major_id: props.anchorMajorId,
        share_scope: 'all',
      }
    } else if (scopeMode.value === 'college') {
      const ids = anchorCollegeMajors.value.map((m) => m.id)
      payload = {
        course_id: currentCourse.value?.id || props.courseId || undefined,
        course_name: props.courseName.trim(),
        anchor_major_id: props.anchorMajorId,
        share_scope: 'shared',
        shared_major_ids: ids,
      }
    } else {
      const ids = Array.from(new Set([...lockedIds.value, ...selectedMajorIds.value]))
      if (ids.length === 0) {
        error.value = '请至少选择一个需要共享的专业'
        saving.value = false
        return
      }
      payload = {
        course_id: currentCourse.value?.id || props.courseId || undefined,
        course_name: props.courseName.trim(),
        anchor_major_id: props.anchorMajorId,
        share_scope: 'shared',
        shared_major_ids: ids,
      }
    }
    const res = await apiRequest<{ message: string }>('/api/courses/link-majors', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    snackbar.show(res.message || '课程共享范围已更新')
    emit('updated')
    emit('update:open', false)
  } catch (e) {
    error.value = (e as Error).message || '更新课程共享范围失败'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <MDialog
    :open="open"
    size="md"
    :title="`设置「${courseName}」共享专业`"
    @update:open="emit('update:open', $event)"
  >
    <div v-if="loading" class="flex flex-col items-center justify-center gap-2 py-8">
      <MLoadingIndicator :size="36" label="加载共享信息..." />
    </div>

    <div v-else class="space-y-4">
      <div v-if="currentCourse" class="flex flex-wrap items-center gap-2 rounded-xl bg-surface-container-low px-3.5 py-2.5">
        <span class="typescale-label-md text-on-surface-variant">当前可见范围：</span>
        <MTag
          :label="formatCourseShareLabel(currentCourse)"
          :tone="currentCourse.share_scope === 'all' ? 'tertiary' : 'secondary'"
        />
        <span
          v-if="currentCourse.shared_majors && currentCourse.shared_majors.length > 0 && currentCourse.share_scope !== 'all'"
          class="typescale-body-sm text-on-surface-variant"
        >
          （{{ currentCourse.shared_majors.map((m) => m.name).join('、') }}）
        </span>
      </div>

      <div class="space-y-2">
        <span class="block typescale-label-lg text-on-surface">扩展适用专业范围</span>
        <MSegmentedButton
          v-model="scopeMode"
          :items="scopeItems"
          density="compact"
          aria-label="选择课程扩展共享范围"
        />
      </div>

      <MBanner v-if="scopeMode === 'all'" tone="info">
        设为全校通用后，全校所有专业目录下都能直接看到这门课程及其全部资料（如需降级收窄范围，可联系管理员在后台调整）。
      </MBanner>

      <MBanner v-else-if="scopeMode === 'college'" tone="info">
        将同步关联「{{ anchorMajor?.college }}」下全部 {{ anchorCollegeMajors.length }} 个专业：{{ anchorCollegeMajors.map((m) => m.name).join('、') }}。
      </MBanner>

      <MajorMultiPicker
        v-else
        v-model="selectedMajorIds"
        :majors="majors"
        :locked-major-ids="lockedIds"
        :primary-college="anchorMajor?.college"
      />

      <MBanner v-if="error" tone="error">{{ error }}</MBanner>
    </div>

    <template #actions="{ close }">
      <MButton type="button" variant="text" :disabled="saving" @click="close">取消</MButton>
      <MButton type="button" variant="filled" :loading="saving" @click="saveSharing">
        确认同步
      </MButton>
    </template>
  </MDialog>
</template>
