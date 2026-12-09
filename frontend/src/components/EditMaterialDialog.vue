<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { apiRequest } from '../api/client'
import {
  MBanner,
  MButton,
  MChip,
  MDialog,
  MSegmentedButton,
  MSelect,
  MTextarea,
  MTextField,
  useDebouncedFn,
  useSnackbar,
} from '../m3'
import { useAuthStore } from '../stores/auth'
import { useCatalogStore } from '../stores/catalog'
import type { CollectionSummary, Course, Major, Material, MaterialCategory } from '../types'
import { ACADEMIC_GRADES, filterMajorsByCollege, listColleges } from '../utils/catalog'
import { MATERIAL_TAGS, SEMESTER_OPTIONS, gradeLabel } from '../utils/format'

const props = defineProps<{
  material: Material | null
  majors: Major[]
}>()

const emit = defineEmits<{
  close: []
  updated: [item: Material]
}>()

const auth = useAuthStore()
const catalog = useCatalogStore()
const snackbar = useSnackbar()

const saving = ref(false)
const error = ref('')

const category = ref<MaterialCategory>('course')
const title = ref('')
const description = ref('')
const semester = ref<string>('通用')
const selectedTags = ref<string[]>([])
const customTagInput = ref('')

const selectedCollege = ref('')
const majorId = ref<number>(0)
const grade = ref<number>(0)
const courseId = ref<number | undefined>(undefined)
const courseName = ref('')
const courses = ref<Course[]>([])
const searchingCourses = ref(false)
const courseSearchResults = ref<Course[]>([])

const myCollections = ref<CollectionSummary[]>([])
const publicCollections = ref<CollectionSummary[]>([])
const publicCollectionId = ref<number | ''>('')
const personalCollectionId = ref<number | ''>('')

let hydrating = false

const isUploader = computed(() => Boolean(auth.user && props.material && auth.user.id === props.material.uploader_id))

const categoryOptions: Array<{ value: MaterialCategory; label: string }> = [
  { value: 'course', label: '课程资料' },
  { value: 'major', label: '专业资料' },
]

const gradeOptions = [...ACADEMIC_GRADES, { value: 0, label: '通用' }]
const semesterOptions = SEMESTER_OPTIONS.map((s) => ({ value: s, label: s }))

const colleges = computed(() => listColleges(props.majors))
const collegeOptions = computed(() => colleges.value.map((c) => ({ value: c, label: c })))
const filteredMajors = computed(() => filterMajorsByCollege(props.majors, selectedCollege.value))
const majorOptions = computed(() => filteredMajors.value.map((m) => ({ value: m.id, label: m.name })))

const activeCourses = computed(() =>
  courseSearchResults.value.length > 0 ? courseSearchResults.value : courses.value,
)
const courseOptions = computed(() =>
  activeCourses.value.map((c) => ({
    value: c.id,
    label: c.name,
    hint: `${gradeLabel(c.grade)}${c.material_count ? ` · ${c.material_count} 份` : ''}`,
  })),
)

const personalCollectionOptions = computed(() =>
  myCollections.value.map((c) => ({
    value: c.id,
    label: c.title,
    hint: `${c.total_item_count} 份资料`,
  })),
)
const publicCollectionOptions = computed(() =>
  publicCollections.value.map((c) => ({
    value: c.id,
    label: c.title,
    hint: `${c.item_count} 份资料`,
  })),
)

const customSelectedTags = computed(() =>
  selectedTags.value.filter((t) => !(MATERIAL_TAGS as readonly string[]).includes(t)),
)

function toggleTag(tag: string) {
  if (selectedTags.value.includes(tag)) {
    selectedTags.value = selectedTags.value.filter((t) => t !== tag)
  } else if (selectedTags.value.length < 5) {
    selectedTags.value = [...selectedTags.value, tag]
  }
}

function addCustomTag() {
  const tag = customTagInput.value.replace(/,/g, '').trim()
  if (!tag) return
  if (Array.from(tag).length > 16) {
    snackbar.error('单个标签不能超过 16 个字符')
    return
  }
  if (selectedTags.value.includes(tag)) {
    customTagInput.value = ''
    return
  }
  if (selectedTags.value.length >= 5) {
    snackbar.error('最多只能选择 5 个标签')
    return
  }
  selectedTags.value = [...selectedTags.value, tag]
  customTagInput.value = ''
}

async function loadCourses() {
  if (!majorId.value) {
    courses.value = []
    return
  }
  try {
    const params = new URLSearchParams({
      major_id: String(majorId.value),
      grade: String(grade.value),
      include_materials: '1',
    })
    const res = await apiRequest<{ items: Course[] }>(`/api/courses?${params.toString()}`)
    courses.value = res.items
  } catch {
    courses.value = []
  }
}

const debouncedCourseSearch = useDebouncedFn(async (q: string) => {
  const trimmed = q.trim()
  if (!trimmed) {
    courseSearchResults.value = []
    return
  }
  searchingCourses.value = true
  try {
    const params = new URLSearchParams({ scope: 'all', include_materials: '1', q: trimmed })
    if (majorId.value) params.set('major_id', String(majorId.value))
    const res = await apiRequest<{ items: Course[] }>(`/api/courses?${params.toString()}`)
    courseSearchResults.value = res.items
  } catch {
    courseSearchResults.value = []
  } finally {
    searchingCourses.value = false
  }
}, 240)

function onSelectCourse(val: string | number) {
  const found = activeCourses.value.find((c) => c.id === Number(val))
  if (found) {
    courseId.value = found.id
    courseName.value = found.name
  }
}

function onClearCourse() {
  courseId.value = undefined
  courseSearchResults.value = []
}

function onCourseNameInput(val: string) {
  courseName.value = val
  if (courseId.value) {
    const matched = activeCourses.value.find((c) => c.id === courseId.value)
    if (!matched || matched.name.trim().toLowerCase() !== val.trim().toLowerCase()) {
      courseId.value = undefined
    }
  }
}

async function loadCollections() {
  try {
    const requests: Promise<void>[] = [
      apiRequest<{ items: CollectionSummary[] }>('/api/major-collections').then((res) => {
        publicCollections.value = res.items
      }),
    ]
    if (isUploader.value) {
      requests.push(
        apiRequest<{ items: CollectionSummary[] }>('/api/my/collections').then((res) => {
          myCollections.value = res.items
        }),
      )
    } else {
      myCollections.value = []
    }
    await Promise.all(requests)
  } catch {
    // 忽略合集预加载异常，保留表单可用性
  }
}

watch(
  () => props.material,
  async (mat) => {
    if (!mat) return
    hydrating = true
    error.value = ''
    saving.value = false
    courseSearchResults.value = []

    category.value = mat.category === 'major' ? 'major' : 'course'
    title.value = mat.title || ''
    description.value = mat.description || ''
    semester.value = mat.semester?.trim() ? mat.semester : '通用'
    selectedTags.value = [...(mat.tags ?? [])]
    customTagInput.value = ''

    const matchedMajor =
      props.majors.find((m) => m.id === mat.major_id) ??
      props.majors.find((m) => m.code !== 'GENERAL') ??
      props.majors[0]
    selectedCollege.value = matchedMajor?.college ?? ''
    majorId.value = mat.major_id ?? matchedMajor?.id ?? 0
    grade.value = mat.grade ?? 0
    courseId.value = mat.course_id
    courseName.value = mat.course_name || ''

    const pubCol = mat.collections?.find((c) => c.scope === 'public')
    const persCol = mat.collections?.find((c) => c.scope !== 'public')
    publicCollectionId.value = pubCol?.id ?? ''
    personalCollectionId.value = persCol?.id ?? ''

    await Promise.all([loadCollections(), loadCourses()])
    hydrating = false
  },
)

watch(selectedCollege, () => {
  if (hydrating) return
  const first = filteredMajors.value[0]
  if (first && !filteredMajors.value.some((m) => m.id === majorId.value)) {
    majorId.value = first.id
  }
})

watch([majorId, grade], () => {
  if (hydrating || !props.material) return
  loadCourses()
})

function requestClose() {
  if (saving.value) return
  emit('close')
}

async function submit() {
  if (!props.material || saving.value) return
  const trimmedTitle = title.value.trim()
  if (!trimmedTitle) {
    error.value = '资料标题不能为空'
    return
  }
  if (Array.from(trimmedTitle).length > 200) {
    error.value = '资料标题长度不能超过 200 个字符'
    return
  }

  const payload: Record<string, unknown> = {
    category: category.value,
    title: trimmedTitle,
    description: description.value.trim(),
    semester: semester.value === '通用' ? '' : semester.value,
    tags: selectedTags.value,
  }

  if (category.value === 'course') {
    if (!majorId.value) {
      error.value = '请选择所属专业'
      return
    }
    const trimmedCourse = courseName.value.trim()
    if (!trimmedCourse) {
      error.value = '请填写课程名称'
      return
    }
    payload.major_id = majorId.value
    payload.grade = grade.value
    payload.course_name = trimmedCourse
    if (courseId.value) {
      payload.course_id = courseId.value
    } else if (
      props.material.course_id &&
      trimmedCourse.toLowerCase() !== (props.material.course_name || '').trim().toLowerCase()
    ) {
      payload.course_id = 0
    }
    if (isUploader.value) {
      payload.collection_id = personalCollectionId.value ? Number(personalCollectionId.value) : 0
    }
  } else {
    if (!publicCollectionId.value) {
      error.value = '专业资料必须选择一个专业专题'
      return
    }
    payload.collection_id = Number(publicCollectionId.value)
    if (isUploader.value) {
      payload.personal_collection_id = personalCollectionId.value ? Number(personalCollectionId.value) : 0
    }
  }

  saving.value = true
  error.value = ''
  try {
    const res = await apiRequest<{ message: string; item: Material }>(`/api/materials/${props.material.id}`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    })
    snackbar.show(res.message || '资料信息已更新')
    catalog.notifyUploaded()
    emit('updated', res.item)
    emit('close')
  } catch (e) {
    error.value = (e as Error).message || '更新资料失败，请稍后重试'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <MDialog
    :open="!!material"
    size="lg"
    title="编辑资料信息"
    icon="edit"
    :dismissible="!saving"
    @update:open="!$event && requestClose()"
  >
    <div v-if="material" class="space-y-4">
      <div class="rounded-xl bg-surface-container-low px-3.5 py-2.5 typescale-body-sm text-on-surface-variant">
        <span class="font-medium text-on-surface">原文件：</span>{{ material.file_name }}（就地修改元数据，无需重新上传）
      </div>

      <div class="space-y-2">
        <span class="block typescale-label-lg text-on-surface">资料分类</span>
        <MSegmentedButton
          v-model="category"
          :items="categoryOptions"
          aria-label="切换资料分类"
          @update:model-value="error = ''"
        />
      </div>

      <MTextField
        v-model="title"
        label="资料标题"
        required
        :maxlength="200"
        placeholder="输入资料标题"
      />

      <MTextarea
        v-model="description"
        label="资料简介（可选）"
        :rows="2"
        placeholder="补充说明适用版本、章节范围、考察重点等"
      />

      <template v-if="category === 'course'">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <MSelect v-model="selectedCollege" label="学院" required :options="collegeOptions" />
          <MSelect v-model="majorId" label="专业" required :options="majorOptions" />
        </div>

        <div class="space-y-2">
          <span class="block typescale-label-lg text-on-surface">适用年级</span>
          <MSegmentedButton v-model="grade" :items="gradeOptions" density="compact" />
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <MSelect
            :model-value="courseId ?? ''"
            label="匹配已有课程（可选）"
            :options="courseOptions"
            placeholder="搜索已有课程，或在右侧输入"
            empty-text="暂无匹配课程，请在右侧输入"
            searchable
            remote-search
            :search-loading="searchingCourses"
            search-placeholder="搜索课程名称..."
            clearable
            @update:model-value="onSelectCourse"
            @clear="onClearCourse"
            @search="debouncedCourseSearch.run($event)"
          />
          <MTextField
            :model-value="courseName"
            label="课程名称"
            required
            placeholder="输入课程名称，如：计算机网络"
            @update:model-value="onCourseNameInput"
          />
        </div>
      </template>

      <template v-else>
        <MSelect
          v-model="publicCollectionId"
          label="所属专业专题（公共）"
          required
          placeholder="请选择专业专题"
          empty-text="暂无专业专题"
          searchable
          search-placeholder="搜索专业专题..."
          :options="publicCollectionOptions"
        />
      </template>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <MSelect
          v-if="isUploader"
          v-model="personalCollectionId"
          label="所属个人合集（可选）"
          placeholder="暂不加入个人合集"
          empty-text="你还没有创建过个人合集"
          searchable
          search-placeholder="搜索我的合集..."
          clearable
          :options="personalCollectionOptions"
        />
        <MSelect v-model="semester" label="学年学期（可选）" :options="semesterOptions" />
      </div>

      <div class="space-y-2">
        <span class="block typescale-label-lg text-on-surface">资料标签（最多 5 个）</span>
        <div class="flex flex-wrap gap-1.5">
          <MChip
            v-for="tag in MATERIAL_TAGS"
            :key="tag"
            variant="filter"
            :label="tag"
            :selected="selectedTags.includes(tag)"
            @update:selected="toggleTag(tag)"
          />
          <MChip
            v-for="tag in customSelectedTags"
            :key="`custom-${tag}`"
            variant="filter"
            :label="tag"
            selected
            @update:selected="toggleTag(tag)"
          />
        </div>
        <div class="flex items-center gap-2 pt-1">
          <MTextField
            v-model="customTagInput"
            placeholder="输入自定义标签（最多 16 字，回车添加）"
            :maxlength="16"
            class="max-w-xs flex-1"
            @keydown.enter.prevent="addCustomTag"
          />
          <MButton
            type="button"
            variant="tonal"
            size="s"
            :disabled="!customTagInput.trim() || selectedTags.length >= 5"
            @click="addCustomTag"
          >
            添加标签
          </MButton>
        </div>
      </div>

      <MBanner v-if="error" tone="error">{{ error }}</MBanner>
    </div>

    <template #actions>
      <MButton type="button" variant="text" :disabled="saving" @click="requestClose">取消</MButton>
      <MButton type="button" variant="filled" icon="save" :loading="saving" @click="submit">
        保存修改
      </MButton>
    </template>
  </MDialog>
</template>
