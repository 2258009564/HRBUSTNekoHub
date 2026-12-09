<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  deleteAdminCourse,
  importCourses,
  listAdminCourses,
  listMajors,
  updateCourseSharing,
} from '../api/admin'
import { usePagedList } from '../composables/usePagedList'
import {
  MBanner,
  MButton,
  MCard,
  MCheckbox,
  MChip,
  MDataTable,
  MDataTableToolbar,
  MDialog,
  MIcon,
  MPagination,
  MSearchBar,
  MSegmentedButton,
  MTag,
  MTextarea,
  useDebouncedFn,
  useSnackbar,
  type MDataTableColumn,
} from '../m3'
import type { AdminCourse, CourseImportItem, CourseShareScope, Major } from '../types'
import { gradeLabel } from '../utils/format'

const snackbar = useSnackbar()

const activeTab = ref<'manage' | 'import'>('manage')
const majors = ref<Major[]>([])

/* ------------------------------------------------------------------ 课程共享管理 */
const scopeFilter = ref<string>('')
const courseSearch = ref('')

const courseList = usePagedList<AdminCourse>(listAdminCourses, {
  extraParams: () => ({ share_scope: scopeFilter.value }),
  onError: (error) => snackbar.error((error as Error).message || '加载课程列表失败'),
})

const debouncedCourseSearch = useDebouncedFn(() => courseList.setQuery(courseSearch.value), 300)

function setScopeFilter(next: string) {
  scopeFilter.value = next
  courseList.page.value = 1
  courseList.load()
}

const scopeFilterItems = [
  { value: '', label: '全部' },
  { value: 'major', label: '仅主专业' },
  { value: 'shared', label: '多专业共享' },
  { value: 'all', label: '全校通用' },
]

const manageColumns: MDataTableColumn[] = [
  { key: 'name', label: '课程名称 / 年级', sortable: true },
  { key: 'major_name', label: '主归属专业' },
  { key: 'share_scope', label: '跨专业共享范围' },
  { key: 'material_count', label: '资料数', align: 'end' },
]

function shareScopeTag(scope: CourseShareScope): { label: string; tone: 'primary' | 'secondary' | 'tertiary' | 'neutral' } {
  switch (scope) {
    case 'all':
      return { label: '全校通用', tone: 'tertiary' }
    case 'shared':
      return { label: '多专业共享', tone: 'secondary' }
    default:
      return { label: '仅主专业', tone: 'neutral' }
  }
}

function formatSharedMajorNames(row: AdminCourse): string {
  return (
    row.shared_majors
      ?.map((m) => (m.grade && m.grade > 0 ? `${m.name}（${gradeLabel(m.grade)}）` : m.name))
      .join('、') ?? ''
  )
}

function formatAllOverrideNames(row: AdminCourse): string {
  if (!row.major_grades) return ''
  const entries = Object.entries(row.major_grades).filter(([, g]) => g > 0)
  if (entries.length === 0) return ''
  return entries
    .map(([mid, g]) => {
      const m = majorMap.value.get(Number(mid))
      return `${m ? m.name : `#${mid}`}（${gradeLabel(g)}）`
    })
    .join('、')
}

// 编辑共享弹窗
const editDialogOpen = ref(false)
const editingCourse = ref<AdminCourse | null>(null)
const editScope = ref<CourseShareScope>('major')
const editMajorIds = ref<number[]>([])
const editMajorGrades = ref<Record<number, number>>({})
const overrideMajorIdInput = ref<number>(0)
const overrideGradeInput = ref<number>(2)
const majorSearch = ref('')
const savingSharing = ref(false)

const gradeOverrideOptions = [
  { value: 0, label: '跟随默认' },
  { value: 1, label: '大一' },
  { value: 2, label: '大二' },
  { value: 3, label: '大三' },
  { value: 4, label: '大四' },
]

const selectableMajors = computed(() => majors.value.filter((m) => m.code !== 'GENERAL'))
const majorMap = computed(() => new Map(majors.value.map((m) => [m.id, m])))

const filteredMajorGroups = computed(() => {
  const q = majorSearch.value.trim().toLowerCase()
  const map = new Map<string, Major[]>()
  for (const m of selectableMajors.value) {
    if (q && !m.college.toLowerCase().includes(q) && !m.name.toLowerCase().includes(q)) continue
    const list = map.get(m.college) ?? []
    list.push(m)
    map.set(m.college, list)
  }
  return Array.from(map.entries()).map(([college, list]) => ({ college, majors: list }))
})

function openEditSharing(course: AdminCourse) {
  editingCourse.value = course
  editScope.value = course.share_scope || 'major'
  const initIds = new Set<number>(course.shared_major_ids ?? [])
  if (course.major_id) {
    const m = majorMap.value.get(course.major_id)
    if (m && m.code !== 'GENERAL') initIds.add(course.major_id)
  }
  editMajorIds.value = Array.from(initIds)
  const grades: Record<number, number> = {}
  if (course.major_grades) {
    for (const [mid, g] of Object.entries(course.major_grades)) {
      if (g > 0) grades[Number(mid)] = g
    }
  }
  for (const m of course.shared_majors ?? []) {
    if (m.grade && m.grade > 0) grades[m.id] = m.grade
  }
  editMajorGrades.value = grades
  overrideMajorIdInput.value = selectableMajors.value[0]?.id ?? 0
  overrideGradeInput.value = course.grade > 0 ? course.grade : 2
  majorSearch.value = ''
  editDialogOpen.value = true
}

function setMajorGradeOverride(mid: number, g: number) {
  const next = { ...editMajorGrades.value }
  if (g > 0 && g <= 4) next[mid] = g
  else delete next[mid]
  editMajorGrades.value = next
}

function addAllScopeGradeOverride() {
  if (!overrideMajorIdInput.value || overrideGradeInput.value < 1 || overrideGradeInput.value > 4) return
  setMajorGradeOverride(overrideMajorIdInput.value, overrideGradeInput.value)
}

function toggleEditMajor(id: number, checked: boolean) {
  const next = new Set(editMajorIds.value)
  if (checked) next.add(id)
  else next.delete(id)
  editMajorIds.value = Array.from(next)
}

function selectCollegeInEdit(college: string) {
  const next = new Set(editMajorIds.value)
  for (const m of selectableMajors.value) {
    if (m.college === college) next.add(m.id)
  }
  editMajorIds.value = Array.from(next)
}

async function submitEditSharing() {
  if (!editingCourse.value || savingSharing.value) return
  if (editScope.value === 'shared' && editMajorIds.value.length === 0) {
    snackbar.error('多专业共享至少需要选择 1 个专业')
    return
  }
  const majorGradesPayload: Record<number, number> = {}
  if (editScope.value === 'shared') {
    for (const mid of editMajorIds.value) {
      const g = editMajorGrades.value[mid] ?? 0
      if (g >= 0 && g <= 4) majorGradesPayload[mid] = g
    }
  } else if (editScope.value === 'all') {
    for (const [midStr, g] of Object.entries(editMajorGrades.value)) {
      const mid = Number(midStr)
      if (g >= 1 && g <= 4) {
        majorGradesPayload[mid] = g
      }
    }
  }
  savingSharing.value = true
  try {
    const res = await updateCourseSharing(editingCourse.value.id, {
      share_scope: editScope.value,
      shared_major_ids: editScope.value === 'shared' ? editMajorIds.value : [],
      major_grades: Object.keys(majorGradesPayload).length > 0 ? majorGradesPayload : undefined,
    })
    snackbar.show(res.message || '已更新课程共享设置')
    editDialogOpen.value = false
    await courseList.refresh()
  } catch (e) {
    snackbar.error((e as Error).message || '更新课程共享设置失败')
  } finally {
    savingSharing.value = false
  }
}

// 删除课程记录弹窗
const deleteConfirm = ref<{ open: boolean; course: AdminCourse | null; submitting: boolean }>({
  open: false,
  course: null,
  submitting: false,
})

function askDeleteCourse(course: AdminCourse) {
  deleteConfirm.value = { open: true, course, submitting: false }
}

async function confirmDeleteCourse() {
  if (!deleteConfirm.value.course || deleteConfirm.value.submitting) return
  deleteConfirm.value.submitting = true
  try {
    await deleteAdminCourse(deleteConfirm.value.course.id)
    snackbar.show('已删除课程记录（原资料文件已保留）')
    deleteConfirm.value.open = false
    await courseList.refresh()
  } catch (e) {
    snackbar.error((e as Error).message || '删除失败')
  } finally {
    deleteConfirm.value.submitting = false
  }
}

/* ------------------------------------------------------------------ JSON 批量导入 */
const json = ref('')
const parsed = ref<CourseImportItem[]>([])
const errors = ref<string[]>([])
const submitting = ref(false)
const inserted = ref<number | null>(null)

const SAMPLE = JSON.stringify(
  [
    { major_code: '', grade: 0, name: '大学生心理健康', share_scope: 'all' },
    { major_code: '080901', grade: 2, name: '数据结构', share_scope: 'shared', shared_major_codes: ['080902', '080903'] },
  ],
  null,
  2,
)

const majorNames = computed(() => new Map(majors.value.map((major) => [major.code, major.name])))

const importColumns: MDataTableColumn[] = [
  { key: 'name', label: '课程名称' },
  { key: 'major_code', label: '专业（major_code）' },
  { key: 'share_scope', label: '共享设置' },
  { key: 'grade', label: '年级', align: 'end' },
]

function parse() {
  errors.value = []
  parsed.value = []
  inserted.value = null

  let data: unknown
  try {
    data = JSON.parse(json.value)
  } catch (error) {
    errors.value = [`JSON 解析失败：${(error as Error).message}`]
    return
  }

  if (!Array.isArray(data)) {
    errors.value = ['需要传入 JSON 数组，例如 [{ "major_code": "", "grade": 1, "name": "编译原理" }]']
    return
  }

  const items: CourseImportItem[] = []
  const problems: string[] = []

  data.forEach((raw, index) => {
    const row = index + 1
    if (!raw || typeof raw !== 'object') {
      problems.push(`第 ${row} 项不是对象`)
      return
    }
    const record = raw as Record<string, unknown>
    const name = typeof record.name === 'string' ? record.name.trim() : ''
    if (!name) {
      problems.push(`第 ${row} 项缺少 name`)
      return
    }
    const grade = Number(record.grade ?? 0)
    if (!Number.isInteger(grade) || grade < 0 || grade > 4) {
      problems.push(`第 ${row} 项 grade 需为 0（通用）或 1~4`)
      return
    }
    const code = typeof record.major_code === 'string' ? record.major_code.trim() : ''
    if (code && !majorNames.value.has(code)) {
      problems.push(`第 ${row} 项 major_code「${code}」不存在于专业列表`)
      return
    }
    const rawScope = typeof record.share_scope === 'string' ? record.share_scope.trim() : ''
    if (rawScope && rawScope !== 'major' && rawScope !== 'shared' && rawScope !== 'all') {
      problems.push(`第 ${row} 项 share_scope 需为 major / shared / all`)
      return
    }
    let sharedCodes: string[] | undefined
    if (Array.isArray(record.shared_major_codes)) {
      sharedCodes = []
      for (const sc of record.shared_major_codes) {
        if (typeof sc !== 'string' || !majorNames.value.has(sc.trim())) {
          problems.push(`第 ${row} 项 shared_major_codes 包含未知代码「${String(sc)}」`)
          return
        }
        sharedCodes.push(sc.trim())
      }
    }
    let majorGrades: Record<string, number> | undefined
    if (record.major_grades && typeof record.major_grades === 'object' && !Array.isArray(record.major_grades)) {
      majorGrades = {}
      for (const [k, v] of Object.entries(record.major_grades as Record<string, unknown>)) {
        const sc = k.trim()
        const g = Number(v)
        if (!majorNames.value.has(sc)) {
          problems.push(`第 ${row} 项 major_grades 包含未知代码「${sc}」`)
          return
        }
        if (!Number.isInteger(g) || g < 0 || g > 4) {
          problems.push(`第 ${row} 项 major_grades[${sc}] 年级需为 0~4`)
          return
        }
        majorGrades[sc] = g
      }
    }
    items.push({
      major_code: code || undefined,
      grade,
      name,
      share_scope: (rawScope as CourseShareScope) || undefined,
      shared_major_codes: sharedCodes,
      major_grades: majorGrades,
    })
  })

  if (problems.length > 0) {
    errors.value = problems
    return
  }

  parsed.value = items
}

async function submit() {
  if (parsed.value.length === 0) return
  submitting.value = true
  try {
    const res = await importCourses(parsed.value)
    inserted.value = res.inserted
    snackbar.show(`导入完成，新增 ${res.inserted} 门课程`)
    courseList.refresh()
  } catch (error) {
    snackbar.error((error as Error).message || '导入失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  try {
    const [majorsRes] = await Promise.all([listMajors(), courseList.load()])
    majors.value = majorsRes.items
  } catch (error) {
    snackbar.error((error as Error).message || '加载专业列表失败')
  }
})
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="typescale-title-lg text-on-surface">课程与跨专业共享管理</h2>
        <p class="mt-1 typescale-body-md text-on-surface-variant">
          管理全校课程的适用专业与通用范围（支持修正误标的跨专业课程），或通过 JSON 批量导入课程目录。
        </p>
      </div>
      <MSegmentedButton
        v-model="activeTab"
        :items="[
          { value: 'manage', label: '课程共享管理', icon: 'school' },
          { value: 'import', label: 'JSON 批量导入', icon: 'data_object' },
        ]"
        density="compact"
        aria-label="切换课程管理模式"
      />
    </div>

    <!-- 1. 课程共享管理 -->
    <template v-if="activeTab === 'manage'">
      <MDataTableToolbar title="全站课程目录" :count="courseList.total.value">
        <template #filters>
          <MSearchBar
            v-model="courseSearch"
            class="h-10 w-full sm:w-80"
            placeholder="搜索课程名称..."
            @update:model-value="debouncedCourseSearch.run()"
            @submit="courseList.setQuery($event)"
          />
          <MSegmentedButton
            :model-value="scopeFilter"
            :items="scopeFilterItems"
            density="compact"
            aria-label="按共享范围筛选"
            @update:model-value="setScopeFilter(String($event))"
          />
        </template>
      </MDataTableToolbar>

      <MDataTable
        :rows="courseList.items.value"
        :columns="manageColumns"
        :loading="courseList.loading.value"
        :sort-by="courseList.sortBy.value"
        :sort-order="courseList.order.value"
        empty-title="暂无课程记录"
        empty-description="用户上传资料或导入课程后会自动汇总于此"
        aria-label="课程列表"
        @sort="courseList.setSort($event.key, $event.order)"
      >
        <template #cell-name="{ row }">
          <div class="font-medium text-on-surface">{{ row.name }}</div>
          <div class="typescale-body-sm text-on-surface-variant">{{ gradeLabel(row.grade) }}</div>
        </template>

        <template #cell-major_name="{ row }">
          <span>{{ row.major_name || '公共基础' }}</span>
        </template>

        <template #cell-share_scope="{ row }">
          <div class="space-y-1">
            <MTag
              :label="shareScopeTag(row.share_scope).label"
              :tone="shareScopeTag(row.share_scope).tone"
            />
            <div
              v-if="row.share_scope === 'shared' && row.shared_majors && row.shared_majors.length > 0"
              class="max-w-md truncate typescale-body-sm text-on-surface-variant"
              :title="formatSharedMajorNames(row as AdminCourse)"
            >
              {{ formatSharedMajorNames(row as AdminCourse) }}
            </div>
            <div
              v-else-if="row.share_scope === 'all' && formatAllOverrideNames(row as AdminCourse)"
              class="max-w-md truncate typescale-body-sm text-on-surface-variant"
              :title="formatAllOverrideNames(row as AdminCourse)"
            >
              差异化年级：{{ formatAllOverrideNames(row as AdminCourse) }}
            </div>
          </div>
        </template>

        <template #cell-material_count="{ row }">
          <span class="tabular-nums">{{ row.material_count ?? 0 }}</span>
        </template>

        <template #row-actions="{ row }">
          <div class="flex justify-end gap-1">
            <MButton
              variant="text"
              size="s"
              icon="edit"
              @click="openEditSharing(row as AdminCourse)"
            >
              管理共享
            </MButton>
            <MButton
              variant="text"
              size="s"
              tone="error"
              icon="delete"
              @click="askDeleteCourse(row as AdminCourse)"
            >
              删除
            </MButton>
          </div>
        </template>
      </MDataTable>

      <MPagination
        v-if="courseList.pageCount.value > 1"
        :page="courseList.page.value"
        :page-count="courseList.pageCount.value"
        @update:page="courseList.setPage($event)"
      />
    </template>

    <!-- 2. JSON 批量导入 -->
    <template v-else>
      <MCard variant="outlined" class="space-y-3">
        <p class="typescale-body-md text-on-surface-variant">
          传入 JSON 数组，每项包含 <code>name</code>（必填）、<code>grade</code>（0 通用 / 1~4）、<code>major_code</code>（留空表示公共课），可选
          <code>share_scope</code>（<code>major</code> / <code>shared</code> / <code>all</code>）、<code>shared_major_codes</code> 与 <code>major_grades</code>（如 <code>{"080902": 2}</code>）。
        </p>

        <MTextarea
          v-model="json"
          label="课程 JSON"
          :rows="10"
          placeholder='[{"major_code": "080901", "grade": 2, "name": "数据结构", "share_scope": "shared", "shared_major_codes": ["080902"]}]'
        />

        <div class="flex flex-wrap items-center gap-2">
          <MButton variant="tonal" size="s" icon="data_object" @click="json = SAMPLE">
            填入示例
          </MButton>
          <MButton variant="filled" size="s" icon="rule" @click="parse">解析并校验</MButton>
          <MButton
            variant="filled"
            size="s"
            icon="upload"
            :disabled="parsed.length === 0"
            :loading="submitting"
            @click="submit"
          >
            导入 {{ parsed.length }} 门课程
          </MButton>
        </div>

        <MBanner v-if="errors.length > 0" tone="error" title="校验未通过">
          <ul class="list-inside list-disc">
            <li v-for="message in errors" :key="message">{{ message }}</li>
          </ul>
        </MBanner>

        <MBanner v-if="inserted !== null" tone="success" title="导入完成">
          新增 {{ inserted }} 门课程（已存在课程会自动增量同步共享设置）。
        </MBanner>
      </MCard>

      <MCard v-if="parsed.length > 0" variant="outlined" padding="none">
        <div class="px-5 pt-5">
          <h3 class="typescale-title-md text-on-surface">待导入预览（{{ parsed.length }}）</h3>
        </div>
        <MDataTable :rows="parsed" :columns="importColumns" row-key="name" aria-label="待导入课程">
          <template #cell-major_code="{ row }">
            <span v-if="row.major_code">
              {{ row.major_code }}
              <span class="typescale-body-sm text-on-surface-variant">
                （{{ majorNames.get(row.major_code) }}）
              </span>
            </span>
            <span v-else class="text-on-surface-variant">公共课</span>
          </template>
          <template #cell-share_scope="{ row }">
            <span v-if="row.share_scope === 'all' || !row.major_code">全校通用</span>
            <span v-else-if="row.shared_major_codes && row.shared_major_codes.length > 0">
              共享：{{ row.shared_major_codes.join(', ') }}
            </span>
            <span v-else class="text-on-surface-variant">仅主专业</span>
          </template>
          <template #cell-grade="{ row }">{{ gradeLabel(row.grade) }}</template>
        </MDataTable>
      </MCard>

      <details class="rounded-xl bg-surface-container-low p-4">
        <summary class="cursor-pointer typescale-title-sm text-on-surface">
          可用的 major_code（{{ majors.length }} 个专业）
        </summary>
        <div class="mt-3 grid grid-cols-1 gap-1 sm:grid-cols-2 lg:grid-cols-3">
          <div
            v-for="major in majors"
            :key="major.id"
            class="truncate typescale-body-sm text-on-surface-variant"
          >
            <code class="text-on-surface">{{ major.code }}</code> · {{ major.name }}
          </div>
        </div>
      </details>
    </template>

    <!-- 编辑课程共享弹窗 -->
    <MDialog
      v-model:open="editDialogOpen"
      size="lg"
      :title="editingCourse ? `管理「${editingCourse.name}」共享范围` : '管理共享范围'"
    >
      <div v-if="editingCourse" class="space-y-4">
        <div class="space-y-2">
          <span class="block typescale-label-lg text-on-surface">可见作用域</span>
          <MSegmentedButton
            v-model="editScope"
            :items="[
              { value: 'major', label: '仅主归属专业' },
              { value: 'shared', label: '指定多个专业' },
              { value: 'all', label: '全校通用' },
            ]"
            aria-label="课程共享范围"
          />
        </div>

        <MBanner v-if="editScope === 'major'" tone="info">
          仅保留主归属专业（{{ editingCourse.major_name || '首个关联专业' }}），已有的其他专业关联将被清除。
        </MBanner>

        <div v-else-if="editScope === 'all'" class="space-y-3">
          <MBanner tone="info">
            设为全校通用后，全校所有专业目录下均可直接查看该课程及其全部资料。
          </MBanner>
          <div class="space-y-2.5 rounded-xl border border-outline-variant/60 bg-surface-container-low p-3.5">
            <span class="block typescale-label-lg text-on-surface">按专业覆盖开课年级（可选）</span>
            <p class="typescale-body-sm text-on-surface-variant">
              如果某专业培养方案开课年级与默认年级（{{ gradeLabel(editingCourse.grade) }}）不同，可单独指定该专业的显示年级：
            </p>
            <div class="flex flex-wrap items-center gap-2">
              <select
                v-model.number="overrideMajorIdInput"
                aria-label="选择需要覆盖年级的专业"
                class="h-9 min-w-44 rounded-lg border border-outline-variant bg-surface px-2.5 typescale-body-sm text-on-surface"
              >
                <option v-for="m in selectableMajors" :key="m.id" :value="m.id">
                  {{ m.college }} · {{ m.name }}
                </option>
              </select>
              <select
                v-model.number="overrideGradeInput"
                aria-label="选择覆盖年级"
                class="h-9 rounded-lg border border-outline-variant bg-surface px-2.5 typescale-body-sm text-on-surface"
              >
                <option :value="1">大一</option>
                <option :value="2">大二</option>
                <option :value="3">大三</option>
                <option :value="4">大四</option>
              </select>
              <MButton type="button" variant="tonal" size="s" icon="add" @click="addAllScopeGradeOverride">
                添加覆盖
              </MButton>
            </div>
            <div v-if="Object.keys(editMajorGrades).length > 0" class="flex flex-wrap gap-1.5 pt-1">
              <MChip
                v-for="(g, midStr) in editMajorGrades"
                :key="midStr"
                variant="input"
                :label="`${majorMap.get(Number(midStr))?.name ?? `#${midStr}`} · ${gradeLabel(g)}`"
                selected
                removable
                @remove="setMajorGradeOverride(Number(midStr), 0)"
              />
            </div>
          </div>
        </div>

        <div v-else class="space-y-3 rounded-xl border border-outline-variant/60 bg-surface-container-low p-3.5">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="typescale-label-lg text-on-surface">
              勾选适用的专业（已选 {{ editMajorIds.length }} 个）
            </span>
            <MButton v-if="editMajorIds.length > 0" variant="text" size="xs" @click="editMajorIds = []">
              清空选择
            </MButton>
          </div>

          <div v-if="editMajorIds.length > 0" class="flex flex-wrap gap-2">
            <div
              v-for="mid in editMajorIds"
              :key="mid"
              class="inline-flex items-center gap-1.5 rounded-full border border-outline-variant/60 bg-surface px-2.5 py-1"
            >
              <span class="typescale-label-md text-on-surface">{{ majorMap.get(mid)?.name ?? `#${mid}` }}</span>
              <select
                :value="editMajorGrades[mid] ?? 0"
                :aria-label="`${majorMap.get(mid)?.name ?? `#${mid}`} 开课年级`"
                class="rounded-md bg-surface-container px-1.5 py-0.5 typescale-label-sm text-on-surface-variant outline-none"
                @change="setMajorGradeOverride(mid, Number(($event.target as HTMLSelectElement).value))"
              >
                <option v-for="opt in gradeOverrideOptions" :key="opt.value" :value="opt.value">
                  {{ opt.label }}
                </option>
              </select>
              <button
                type="button"
                aria-label="移除该专业"
                class="inline-flex h-4 w-4 cursor-pointer items-center justify-center rounded-full text-on-surface-variant hover:bg-on-surface/10"
                @click="toggleEditMajor(mid, false)"
              >
                <MIcon name="close" :size="12" />
              </button>
            </div>
          </div>

          <div class="flex h-9 items-center gap-2 rounded-full border border-outline-variant/70 bg-surface px-3">
            <MIcon name="search" :size="16" class="text-on-surface-variant" />
            <input
              v-model="majorSearch"
              type="search"
              placeholder="搜索学院或专业名称..."
              aria-label="筛选专业"
              autocorrect="off"
              autocapitalize="none"
              spellcheck="false"
              class="min-w-0 flex-1 bg-transparent typescale-body-sm text-on-surface outline-none"
            />
          </div>

          <div class="max-h-60 space-y-3 overflow-y-auto overscroll-contain pr-1">
            <fieldset v-for="group in filteredMajorGroups" :key="group.college" class="space-y-1 border-0 p-0">
              <legend class="flex w-full items-center justify-between pb-1 typescale-label-md text-on-surface-variant">
                <span class="font-medium">{{ group.college }}</span>
                <button
                  type="button"
                  class="cursor-pointer rounded-full px-2 py-0.5 typescale-label-sm text-primary hover:bg-primary/10"
                  @click="selectCollegeInEdit(group.college)"
                >
                  全选本院
                </button>
              </legend>
              <div class="grid grid-cols-1 gap-1 sm:grid-cols-2">
                <div v-for="m in group.majors" :key="m.id" class="rounded-lg px-2 py-1 hover:bg-on-surface/5">
                  <MCheckbox
                    :model-value="editMajorIds.includes(m.id)"
                    @update:model-value="toggleEditMajor(m.id, $event)"
                  >
                    <span class="typescale-body-sm text-on-surface">{{ m.name }}</span>
                  </MCheckbox>
                </div>
              </div>
            </fieldset>
          </div>
        </div>
      </div>

      <template #actions>
        <MButton variant="text" :disabled="savingSharing" @click="editDialogOpen = false">取消</MButton>
        <MButton variant="filled" :loading="savingSharing" @click="submitEditSharing">保存设置</MButton>
      </template>
    </MDialog>

    <!-- 删除课程记录确认弹窗 -->
    <MDialog v-model:open="deleteConfirm.open" title="确认删除课程记录" icon="delete">
      <p v-if="deleteConfirm.course">
        确定要删除课程 <strong>{{ deleteConfirm.course.name }}</strong> 的目录配置吗？已上传的资料文件会完整保留，不会删除文件。
      </p>
      <template #actions>
        <MButton variant="text" :disabled="deleteConfirm.submitting" @click="deleteConfirm.open = false">
          取消
        </MButton>
        <MButton variant="filled" tone="error" :loading="deleteConfirm.submitting" @click="confirmDeleteCourse">
          确认删除
        </MButton>
      </template>
    </MDialog>
  </div>
</template>
