<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { apiRequest } from '../api/client'
import {
  clearUploadSession,
  loadUploadSession,
  saveUploadSession,
  type PersistedUploadSession,
} from '../utils/uploadSession'
import {
  MBanner,
  MButton,
  MChip,
  MDialog,
  MFileDropzone,
  MIcon,
  MProgressLinear,
  MSegmentedButton,
  MSelect,
  MTag,
  MTextField,
  useDebouncedFn,
  useSnackbar,
} from '../m3'
import { useCatalogStore } from '../stores/catalog'
import type { CollectionSummary, Course, Major, Material, MaterialCategory } from '../types'
import {
  ACADEMIC_GRADES,
  filterMajorsByCollege,
  formatCourseShareLabel,
  isCourseVisibleToMajor,
  listColleges,
  looksLikeGeneralCourseName,
} from '../utils/catalog'
import { computeFileSHA256, formatBytes, gradeLabel, MATERIAL_TAGS, SEMESTER_OPTIONS } from '../utils/format'
import MajorMultiPicker from './MajorMultiPicker.vue'

/** 与后端 material_handler.go 的 allowedExtensions 保持一致 */
const ACCEPT = [
  '.pdf', '.doc', '.docx', '.ppt', '.pptx', '.xls', '.xlsx',
  '.zip', '.rar', '.7z', '.md', '.txt', '.png', '.jpg', '.jpeg',
]
/** 与后端 MAX_UPLOAD_SIZE_MB（.env）保持一致，默认 100MB */
const MAX_SIZE = 100 * 1024 * 1024

const props = defineProps<{
  open: boolean
  majors: Major[]
  defaultCollege?: string
  defaultMajorId?: number | null
  defaultGrade?: number | null
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  uploaded: []
  majorAdded: [major: Major]
  collectionCreated: []
}>()

const snackbar = useSnackbar()
const catalog = useCatalogStore()

const steps = ['选择归属目录', '选择文件', '上传完成']
const step = ref(1)

const uploadCategory = ref<MaterialCategory>('course')
const categoryOptions: Array<{ value: MaterialCategory; label: string }> = [
  { value: 'course', label: '课程资料' },
  { value: 'major', label: '专业资料' },
]

interface UploadTask {
  file: File
  hash: string
  status: 'pending' | 'uploading' | 'done' | 'error'
  progress: number
  error?: string
}

const files = ref<File[]>([])
const fileHashes = ref<Map<string, string>>(new Map())
const uploadTasks = ref<UploadTask[]>([])
const selectedCollege = ref('')
const majorId = ref<number>(0)
const grade = ref<number>(1)
const courses = ref<Course[]>([])
const courseSearchResults = ref<Course[]>([])
const courseSearchQuery = ref('')
const searchingCourses = ref(false)
const selectedCourseSnapshot = ref<Course | null>(null)
const selectedCourseId = ref<number | undefined>(undefined)
const courseName = ref('')
const courseNameSuggestions = ref<Course[]>([])

type UploadShareMode = 'major' | 'college' | 'shared' | 'all'
const shareMode = ref<UploadShareMode>('major')
const sharedMajorIds = ref<number[]>([])
const linkingExistingCourse = ref(false)

const myCollections = ref<CollectionSummary[]>([])
const publicCollections = ref<CollectionSummary[]>([])
const selectedCollectionId = ref<number | ''>('')
const selectedPublicCollectionId = ref<number | ''>('')
const showAddCollection = ref(false)
const newCollectionTitle = ref('')
const newCollectionDesc = ref('')
const creatingCollection = ref(false)

const showAddMajor = ref(false)
const newMajorCollege = ref('')
const newMajorName = ref('')
const showAddCourse = ref(false)
const newCourseName = ref('')
const semester = ref<string>('通用')
const selectedTags = ref<string[]>([])
const customTagInput = ref('')
const checkingDuplicate = ref(false)
const duplicateMatches = ref<Array<{ fileName: string; matches: Material[] }>>([])

const semesterOptions = SEMESTER_OPTIONS.map((s) => ({ value: s, label: s }))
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

const uploading = ref(false)
const error = ref('')
const done = ref(false)
const pendingResumeSession = ref<PersistedUploadSession | null>(null)

function onBeforeUnload(event: BeforeUnloadEvent) {
  if (!uploading.value) return
  event.preventDefault()
  event.returnValue = ''
}

onMounted(() => {
  window.addEventListener('beforeunload', onBeforeUnload)
})

onUnmounted(() => {
  window.removeEventListener('beforeunload', onBeforeUnload)
})

const progress = computed(() => {
  if (uploadTasks.value.length === 0) return 0
  const sum = uploadTasks.value.reduce((acc, t) => acc + t.progress, 0)
  return Math.round(sum / uploadTasks.value.length)
})

const hasFailedTasks = computed(() => uploadTasks.value.some((t) => t.status === 'error'))
const succeededCount = computed(() => uploadTasks.value.filter((t) => t.status === 'done').length)

const gradeOptions = [...ACADEMIC_GRADES, { value: 0, label: '通用' }]

const colleges = computed(() => listColleges(props.majors))
const filteredMajors = computed(() => filterMajorsByCollege(props.majors, selectedCollege.value))
const collegeOptions = computed(() => colleges.value.map((college) => ({ value: college, label: college })))
const majorOptions = computed(() => filteredMajors.value.map((major) => ({ value: major.id, label: major.name })))

function formatCourseHint(course: Course): string {
  const scope = formatCourseShareLabel(course)
  const countPart = course.material_count ? ` · ${course.material_count} 份` : ''
  return `${scope} · ${gradeLabel(course.grade)}${countPart}`
}

const selectedMajorObj = computed(
  () => props.majors.find((major) => major.id === majorId.value) ?? null,
)
const isSelectedGeneralMajor = computed(() => selectedMajorObj.value?.code === 'GENERAL')
const sameCollegeMajors = computed(() =>
  filterMajorsByCollege(props.majors, selectedCollege.value).filter((m) => m.code !== 'GENERAL'),
)

const shareScopeOptions = computed(() => [
  { value: 'major', label: '仅本专业', disabled: isSelectedGeneralMajor.value },
  {
    value: 'college',
    label: sameCollegeMajors.value.length > 1 ? `同学院 (${sameCollegeMajors.value.length})` : '同学院共享',
    disabled: isSelectedGeneralMajor.value || sameCollegeMajors.value.length <= 1,
  },
  { value: 'shared', label: '指定多专业', disabled: isSelectedGeneralMajor.value },
  { value: 'all', label: '全校通用' },
])

const matchedExistingCourse = computed<Course | null>(() => {
  const norm = courseName.value.trim().toLowerCase()
  if (!norm) return null
  if (selectedCourseSnapshot.value && selectedCourseSnapshot.value.name.trim().toLowerCase() === norm) {
    return selectedCourseSnapshot.value
  }
  const pool = [...courses.value, ...courseSearchResults.value, ...courseNameSuggestions.value]
  return pool.find((c) => c.name.trim().toLowerCase() === norm) ?? null
})

const matchedCourseCoversSelectedMajor = computed(() =>
  matchedExistingCourse.value ? isCourseVisibleToMajor(matchedExistingCourse.value, majorId.value) : false,
)

const showGeneralCourseHint = computed(
  () =>
    !isSelectedGeneralMajor.value &&
    shareMode.value === 'major' &&
    !matchedExistingCourse.value &&
    looksLikeGeneralCourseName(courseName.value),
)

const effectiveUploadSharePayload = computed(() => {
  if (isSelectedGeneralMajor.value || shareMode.value === 'all') {
    return { share_scope: 'all' as const, shared_major_ids: [] as number[] }
  }
  if (shareMode.value === 'college') {
    return {
      share_scope: 'shared' as const,
      shared_major_ids: sameCollegeMajors.value.map((m) => m.id),
    }
  }
  if (shareMode.value === 'shared') {
    const ids = Array.from(new Set([majorId.value, ...sharedMajorIds.value].filter((id) => id > 0)))
    return {
      share_scope: ids.length > 1 ? ('shared' as const) : ('major' as const),
      shared_major_ids: ids.length > 1 ? ids : [],
    }
  }
  return { share_scope: 'major' as const, shared_major_ids: [] as number[] }
})

const shareScopeSummaryText = computed(() => {
  if (isSelectedGeneralMajor.value || shareMode.value === 'all') {
    return '全校通用（全部专业可见）'
  }
  if (shareMode.value === 'college') {
    return `${selectedCollege.value}全部专业 (${sameCollegeMajors.value.length} 个)`
  }
  if (shareMode.value === 'shared') {
    const count = new Set([majorId.value, ...sharedMajorIds.value].filter((id) => id > 0)).size
    return count > 1 ? `多专业共享 (${count} 个专业)` : selectedMajorName.value
  }
  return selectedMajorName.value
})

const activeCourseList = computed(() => {
  const base = courseSearchQuery.value.trim() ? courseSearchResults.value : courses.value
  if (
    selectedCourseSnapshot.value &&
    !base.some((c) => c.id === selectedCourseSnapshot.value!.id)
  ) {
    return [selectedCourseSnapshot.value, ...base]
  }
  return base
})

const courseOptions = computed(() =>
  activeCourseList.value.map((course) => ({
    value: course.id,
    label: course.name,
    hint: formatCourseHint(course),
  })),
)

const collectionOptions = computed(() =>
  myCollections.value.map((col) => ({
    value: col.id,
    label: col.title,
    hint: `${col.total_item_count} 份资料`,
  })),
)

const publicCollectionOptions = computed(() =>
  publicCollections.value.map((col) => ({
    value: col.id,
    label: col.title,
    hint: `${col.item_count} 份资料`,
  })),
)

const selectedCollectionTitle = computed(
  () => myCollections.value.find((c) => c.id === Number(selectedCollectionId.value))?.title ?? '',
)

const selectedPublicCollectionTitle = computed(
  () => publicCollections.value.find((c) => c.id === Number(selectedPublicCollectionId.value))?.title ?? '',
)

const selectedMajorName = computed(
  () => props.majors.find((major) => major.id === majorId.value)?.name ?? '',
)

const step1Valid = computed(() =>
  uploadCategory.value === 'major'
    ? Boolean(selectedPublicCollectionId.value)
    : !!majorId.value && !!courseName.value.trim(),
)
const titleText = computed(() => `上传学习资料 · ${steps[step.value - 1]}`)

function deriveTitle(fileName: string): string {
  const stripped = fileName.replace(/\.[^.]+$/, '').trim()
  return stripped || fileName
}

function close() {
  emit('update:open', false)
}

async function loadCourses() {
  try {
    const params = new URLSearchParams({ include_materials: '1' })
    if (majorId.value) params.set('major_id', String(majorId.value))
    params.set('grade', String(grade.value))
    const res = await apiRequest<{ items: Course[] }>(`/api/courses?${params.toString()}`)
    courses.value = res.items
  } catch {
    courses.value = []
  }
}

async function loadMyCollections() {
  try {
    const res = await apiRequest<{ items: CollectionSummary[] }>('/api/my/collections')
    myCollections.value = res.items
  } catch {
    myCollections.value = []
  }
}

async function loadPublicCollections() {
  try {
    const res = await apiRequest<{ items: CollectionSummary[] }>('/api/major-collections')
    publicCollections.value = res.items
  } catch {
    publicCollections.value = []
  }
}

const debouncedRemoteCourseSearch = useDebouncedFn(async () => {
  const q = courseSearchQuery.value.trim()
  if (!q) {
    courseSearchResults.value = []
    searchingCourses.value = false
    return
  }
  searchingCourses.value = true
  try {
    const params = new URLSearchParams({ q, scope: 'all', include_materials: '1' })
    if (majorId.value) params.set('major_id', String(majorId.value))
    params.set('grade', String(grade.value))
    const res = await apiRequest<{ items: Course[] }>(`/api/courses?${params.toString()}`)
    courseSearchResults.value = res.items
  } catch {
    courseSearchResults.value = []
  } finally {
    searchingCourses.value = false
  }
}, 220)

function onCourseDropdownSearch(q: string) {
  courseSearchQuery.value = q
  if (!q.trim()) {
    debouncedRemoteCourseSearch.cancel()
    courseSearchResults.value = []
    searchingCourses.value = false
    return
  }
  searchingCourses.value = true
  debouncedRemoteCourseSearch.run()
}

const debouncedSuggestCourseNames = useDebouncedFn(async () => {
  const q = courseName.value.trim()
  if (!q || selectedCourseId.value) {
    courseNameSuggestions.value = []
    return
  }
  try {
    const params = new URLSearchParams({ q, scope: 'all', include_materials: '1' })
    if (majorId.value) params.set('major_id', String(majorId.value))
    params.set('grade', String(grade.value))
    const res = await apiRequest<{ items: Course[] }>(`/api/courses?${params.toString()}`)
    courseNameSuggestions.value = res.items.slice(0, 5)
  } catch {
    courseNameSuggestions.value = []
  }
}, 240)

let syncingDefaults = false

watch(
  () => props.open,
  async (open) => {
    if (!open) return
    syncingDefaults = true
    step.value = 1
    uploadCategory.value = catalog.activeCategory
    files.value = []
    fileHashes.value = new Map()
    uploadTasks.value = []
    courseName.value = ''
    selectedCourseId.value = undefined
    selectedCourseSnapshot.value = null
    courseSearchQuery.value = ''
    courseSearchResults.value = []
    courseNameSuggestions.value = []
    shareMode.value = 'major'
    sharedMajorIds.value = []
    linkingExistingCourse.value = false
    selectedCollectionId.value = ''
    selectedPublicCollectionId.value = ''
    showAddCollection.value = false
    newCollectionTitle.value = ''
    newCollectionDesc.value = ''
    error.value = ''
    done.value = false
    uploading.value = false
    showAddMajor.value = false
    showAddCourse.value = false
    semester.value = '通用'
    selectedTags.value = []
    customTagInput.value = ''
    duplicateMatches.value = []
    grade.value =
      props.defaultGrade !== undefined &&
      props.defaultGrade !== null &&
      props.defaultGrade >= 0 &&
      props.defaultGrade <= 4
        ? props.defaultGrade
        : 1

    const presetMajor = props.defaultMajorId
      ? props.majors.find((major) => major.id === props.defaultMajorId)
      : undefined
    if (presetMajor) {
      selectedCollege.value = presetMajor.college
      majorId.value = presetMajor.id
    } else if (props.defaultCollege && colleges.value.includes(props.defaultCollege)) {
      selectedCollege.value = props.defaultCollege
      majorId.value = filteredMajors.value[0]?.id ?? 0
    } else {
      if (colleges.value.length > 0 && !colleges.value.includes(selectedCollege.value)) {
        selectedCollege.value = colleges.value[0]!
      }
      if (filteredMajors.value.length > 0 && !filteredMajors.value.some((m) => m.id === majorId.value)) {
        majorId.value = filteredMajors.value[0]!.id
      }
    }
    await nextTick()
    syncingDefaults = false
    if (isSelectedGeneralMajor.value) {
      shareMode.value = 'all'
    }
    await Promise.all([loadCourses(), loadMyCollections(), loadPublicCollections()])

    pendingResumeSession.value = await loadUploadSession()
  },
)

async function persistSession() {
  if (uploadTasks.value.length === 0) return
  await saveUploadSession({
    category: uploadCategory.value,
    college: selectedCollege.value,
    majorId: majorId.value,
    grade: grade.value,
    courseId: selectedCourseId.value,
    courseName: courseName.value.trim(),
    shareScope: shareMode.value,
    sharedMajorIds: [...sharedMajorIds.value],
    collectionId:
      uploadCategory.value === 'major'
        ? selectedPublicCollectionId.value
          ? Number(selectedPublicCollectionId.value)
          : undefined
        : selectedCollectionId.value
          ? Number(selectedCollectionId.value)
          : undefined,
    personalCollectionId:
      uploadCategory.value === 'major' && selectedCollectionId.value
        ? Number(selectedCollectionId.value)
        : undefined,
    semester: semester.value,
    tags: [...selectedTags.value],
    tasks: uploadTasks.value.map((t) => ({
      key: fileKey(t.file),
      file: t.file,
      hash: t.hash,
      status: t.status === 'uploading' ? 'pending' : t.status,
    })),
  })
}

async function resumeFromSession() {
  const saved = pendingResumeSession.value
  if (!saved) return
  pendingResumeSession.value = null
  syncingDefaults = true
  uploadCategory.value = saved.category ?? 'course'
  selectedCollege.value = saved.college
  majorId.value = saved.majorId
  grade.value = saved.grade
  selectedCourseId.value = saved.courseId
  courseName.value = saved.courseName
  shareMode.value = saved.shareScope ?? 'major'
  sharedMajorIds.value = [...(saved.sharedMajorIds || [])]
  if (uploadCategory.value === 'major') {
    selectedPublicCollectionId.value = saved.collectionId ?? ''
    selectedCollectionId.value = saved.personalCollectionId ?? ''
  } else {
    selectedCollectionId.value = saved.collectionId ?? ''
    selectedPublicCollectionId.value = ''
  }
  semester.value = saved.semester || '通用'
  selectedTags.value = [...(saved.tags || [])]
  files.value = saved.tasks.map((t) => t.file)
  const hashMap = new Map<string, string>()
  for (const t of saved.tasks) {
    if (t.hash) hashMap.set(t.key, t.hash)
  }
  fileHashes.value = hashMap
  uploadTasks.value = saved.tasks.map((t) => ({
    file: t.file,
    hash: t.hash,
    status: t.status === 'done' ? 'done' : 'pending',
    progress: t.status === 'done' ? 100 : 0,
  }))
  await nextTick()
  syncingDefaults = false
  await runTasks(true)
}

async function discardResumeSession() {
  pendingResumeSession.value = null
  await clearUploadSession()
}

function fileKey(target: File) {
  return `${target.name}::${target.size}::${target.lastModified}`
}

watch(files, async (nextFiles) => {
  duplicateMatches.value = []
  if (nextFiles.length === 0) {
    fileHashes.value = new Map()
    return
  }
  checkingDuplicate.value = true
  const foundDuplicates: Array<{ fileName: string; matches: Material[] }> = []
  try {
    for (const item of nextFiles) {
      if (files.value !== nextFiles) return
      const key = fileKey(item)
      let hash = fileHashes.value.get(key) ?? ''
      if (!hash) {
        hash = await computeFileSHA256(item)
        if (files.value !== nextFiles) return
        if (hash) fileHashes.value.set(key, hash)
      }
      if (!hash) continue
      const res = await apiRequest<{ duplicate: boolean; matches: Material[] }>(
        '/api/materials/check-duplicate',
        {
          method: 'POST',
          body: JSON.stringify({ file_hash: hash, major_id: majorId.value }),
        },
      )
      if (files.value !== nextFiles) return
      if (res.matches && res.matches.length > 0) {
        foundDuplicates.push({ fileName: item.name, matches: res.matches })
      }
    }
    if (files.value === nextFiles) {
      duplicateMatches.value = foundDuplicates
    }
  } catch {
    // 查重失败不阻断正常上传
  } finally {
    if (files.value === nextFiles) checkingDuplicate.value = false
  }
})

watch([majorId, grade], () => {
  if (props.open && !syncingDefaults) {
    if (isSelectedGeneralMajor.value) {
      shareMode.value = 'all'
    } else if (shareMode.value === 'all' && !matchedExistingCourse.value) {
      shareMode.value = 'major'
    }
    sharedMajorIds.value = sharedMajorIds.value.filter((id) => id !== majorId.value)
    loadCourses()
  }
})

watch(selectedCollege, () => {
  const first = filteredMajors.value[0]
  if (first && !filteredMajors.value.some((major) => major.id === majorId.value)) {
    majorId.value = first.id
  }
})

function syncShareModeFromCourse(course: Course) {
  if (isSelectedGeneralMajor.value || course.share_scope === 'all') {
    shareMode.value = 'all'
    sharedMajorIds.value = []
  } else if (course.share_scope === 'shared' && course.shared_major_ids && course.shared_major_ids.length > 0) {
    shareMode.value = 'shared'
    sharedMajorIds.value = course.shared_major_ids.filter((id) => id !== majorId.value)
  }
}

function onSelectCourse(value: string | number) {
  const found =
    activeCourseList.value.find((course) => course.id === Number(value)) ??
    courseNameSuggestions.value.find((course) => course.id === Number(value))
  selectedCourseId.value = found?.id
  selectedCourseSnapshot.value = found ?? null
  if (found) {
    courseName.value = found.name
    courseNameSuggestions.value = []
    syncShareModeFromCourse(found)
  }
}

function onClearCourse() {
  selectedCourseId.value = undefined
  selectedCourseSnapshot.value = null
  courseName.value = ''
  courseNameSuggestions.value = []
  if (!isSelectedGeneralMajor.value) {
    shareMode.value = 'major'
    sharedMajorIds.value = []
  }
}

function onCourseNameInput(value: string) {
  courseName.value = value
  if (!value.trim()) {
    courseNameSuggestions.value = []
  }
  if (selectedCourseId.value) {
    const matched = selectedCourseSnapshot.value ?? activeCourseList.value.find((course) => course.id === selectedCourseId.value)
    if (!matched || matched.name !== value.trim()) {
      selectedCourseId.value = undefined
      selectedCourseSnapshot.value = null
    }
  }
  debouncedSuggestCourseNames.run()
}

async function linkMatchedCourseToCurrentMajor(targetCourseName?: string, targetCourseId?: number, removeDupFileName?: string) {
  const name = (targetCourseName || courseName.value).trim()
  if (!majorId.value || !name || linkingExistingCourse.value) return
  linkingExistingCourse.value = true
  error.value = ''
  try {
    await apiRequest('/api/courses/link-majors', {
      method: 'POST',
      body: JSON.stringify({
        course_id: targetCourseId && targetCourseId > 0 ? targetCourseId : undefined,
        course_name: name,
        share_scope: 'shared',
        shared_major_ids: [majorId.value],
      }),
    })
    emit('uploaded')
    snackbar.show(`已将「${name}」关联到「${selectedMajorName.value}」目录，无需重复上传`)
    if (removeDupFileName) {
      files.value = files.value.filter((f) => f.name !== removeDupFileName)
      if (files.value.length === 0) {
        close()
      }
    } else {
      close()
    }
  } catch (e) {
    error.value = (e as Error).message || '关联课程失败'
  } finally {
    linkingExistingCourse.value = false
  }
}

async function createCollectionInline() {
  const title = newCollectionTitle.value.trim()
  if (title.length < 2) {
    error.value = '合集名称至少需要 2 个字符'
    return
  }
  creatingCollection.value = true
  error.value = ''
  try {
    if (uploadCategory.value === 'major') {
      const res = await apiRequest<{ item: CollectionSummary; existed?: boolean }>('/api/major-collections', {
        method: 'POST',
        body: JSON.stringify({
          title,
          description: newCollectionDesc.value.trim(),
        }),
      })
      if (!publicCollections.value.some((c) => c.id === res.item.id)) {
        publicCollections.value = [res.item, ...publicCollections.value]
      }
      selectedPublicCollectionId.value = res.item.id
      showAddCollection.value = false
      newCollectionTitle.value = ''
      newCollectionDesc.value = ''
      emit('collectionCreated')
      catalog.loadPublicCollections(true)
      snackbar.show(
        res.existed
          ? `专业专题「${res.item.title}」已存在，已为你选中`
          : `已创建专业专题「${res.item.title}」并为你选中`,
      )
    } else {
      const res = await apiRequest<{ item: CollectionSummary }>('/api/my/collections', {
        method: 'POST',
        body: JSON.stringify({
          title,
          description: newCollectionDesc.value.trim(),
        }),
      })
      myCollections.value = [res.item, ...myCollections.value]
      selectedCollectionId.value = res.item.id
      showAddCollection.value = false
      newCollectionTitle.value = ''
      newCollectionDesc.value = ''
      emit('collectionCreated')
      snackbar.show(`已创建合集「${res.item.title}」并为你选中`)
    }
  } catch (e) {
    error.value = (e as Error).message || '创建合集失败'
  } finally {
    creatingCollection.value = false
  }
}

async function addMajor() {
  if (!newMajorCollege.value.trim() || !newMajorName.value.trim()) return
  error.value = ''
  try {
    const res = await apiRequest<{ item: Major; existed?: boolean }>('/api/majors', {
      method: 'POST',
      body: JSON.stringify({
        college: newMajorCollege.value.trim(),
        name: newMajorName.value.trim(),
      }),
    })
    emit('majorAdded', res.item)
    selectedCollege.value = res.item.college
    majorId.value = res.item.id
    showAddMajor.value = false
    newMajorCollege.value = ''
    newMajorName.value = ''
    if (res.existed) snackbar.show('该专业已存在，已为你选中')
    else snackbar.show('已新增专业')
  } catch (e) {
    error.value = (e as Error).message || '新增专业失败'
  }
}

async function addCourse() {
  if (!newCourseName.value.trim()) return
  error.value = ''
  try {
    const res = await apiRequest<{ item: Course; existed?: boolean }>('/api/courses', {
      method: 'POST',
      body: JSON.stringify({
        major_id: majorId.value || null,
        grade: grade.value,
        name: newCourseName.value.trim(),
        share_scope: effectiveUploadSharePayload.value.share_scope,
        shared_major_ids: effectiveUploadSharePayload.value.shared_major_ids,
      }),
    })
    await loadCourses()
    selectedCourseId.value = res.item.id
    selectedCourseSnapshot.value = res.item
    courseName.value = res.item.name
    courseNameSuggestions.value = []
    syncShareModeFromCourse(res.item)
    showAddCourse.value = false
    newCourseName.value = ''
    if (res.existed) snackbar.show('该课程已存在，已为你选中')
    else snackbar.show('已新增课程')
  } catch (e) {
    error.value = (e as Error).message || '新增课程失败'
  }
}

function uploadFileViaXHR(
  url: string,
  target: File,
  contentType: string,
  onProgress: (pct: number) => void,
): Promise<void> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('PUT', url, true)
    xhr.setRequestHeader('Content-Type', contentType)
    xhr.upload.onprogress = (event) => {
      if (event.lengthComputable) {
        onProgress(Math.round((event.loaded / event.total) * 100))
      }
    }
    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) resolve()
      else reject(new Error(`文件上传失败 (${xhr.status})，请重试`))
    }
    xhr.onerror = () =>
      reject(new Error('网络连接异常，文件未能上传，请检查网络后重试'))
    xhr.send(target)
  })
}

async function runTasks(retryOnlyFailed = false) {
  if (!step1Valid.value || uploadTasks.value.length === 0) return
  step.value = 3
  uploading.value = true
  error.value = ''
  done.value = false
  pendingResumeSession.value = null
  await persistSession()

  const pendingConfirms: Promise<void>[] = []

  for (const task of uploadTasks.value) {
    if (retryOnlyFailed && task.status === 'done') continue
    task.status = 'uploading'
    task.progress = 0
    task.error = undefined
    try {
      const contentType = task.file.type || 'application/octet-stream'
      const presignPayload =
        uploadCategory.value === 'major'
          ? {
              category: 'major',
              collection_id: Number(selectedPublicCollectionId.value),
              personal_collection_id: selectedCollectionId.value ? Number(selectedCollectionId.value) : undefined,
              title: deriveTitle(task.file.name),
              description: '',
              file_name: task.file.name,
              file_size: task.file.size,
              content_type: contentType,
              file_hash: task.hash || undefined,
              semester: semester.value === '通用' ? '' : semester.value,
              tags: selectedTags.value,
            }
          : {
              category: 'course',
              major_id: majorId.value,
              course_id: selectedCourseId.value,
              course_name: courseName.value.trim(),
              grade: grade.value,
              share_scope: effectiveUploadSharePayload.value.share_scope,
              shared_major_ids: effectiveUploadSharePayload.value.shared_major_ids,
              title: deriveTitle(task.file.name),
              description: '',
              file_name: task.file.name,
              file_size: task.file.size,
              content_type: contentType,
              file_hash: task.hash || undefined,
              semester: semester.value === '通用' ? '' : semester.value,
              tags: selectedTags.value,
              collection_id: selectedCollectionId.value ? Number(selectedCollectionId.value) : undefined,
            }
      const presign = await apiRequest<{ material_id: number; upload_url: string }>(
        '/api/materials/presign-upload',
        {
          method: 'POST',
          body: JSON.stringify(presignPayload),
        },
      )

      await uploadFileViaXHR(presign.upload_url, task.file, contentType, (pct) => {
        task.progress = pct
      })
      task.progress = 100

      // 传完一个文件立即异步确认写入数据库，与下一文件上传并行执行
      const confirmPromise = apiRequest(`/api/materials/${presign.material_id}/confirm`, {
        method: 'POST',
      })
        .then(async () => {
          task.status = 'done'
          emit('uploaded')
          await persistSession()
        })
        .catch(async (e) => {
          task.status = 'error'
          task.error = (e as Error).message || '确认入库失败'
          await persistSession()
        })
      pendingConfirms.push(confirmPromise)
    } catch (e) {
      task.status = 'error'
      task.error = (e as Error).message || '上传失败'
      await persistSession()
    }
  }

  await Promise.all(pendingConfirms)
  uploading.value = false

  if (hasFailedTasks.value) {
    error.value = `${uploadTasks.value.filter((t) => t.status === 'error').length} 个文件上传失败，可点击重试`
  } else {
    done.value = true
    await clearUploadSession()
  }
}

async function submitUpload() {
  if (files.value.length === 0 || !step1Valid.value) return
  uploadTasks.value = files.value.map((f) => ({
    file: f,
    hash: fileHashes.value.get(fileKey(f)) ?? '',
    status: 'pending',
    progress: 0,
  }))
  await runTasks(false)
}
</script>

<template>
  <MDialog :open="open" size="lg" :title="titleText" @update:open="emit('update:open', $event)">
    <div class="mb-5 space-y-3">
      <div class="flex flex-wrap items-center gap-2">
        <template v-for="(label, index) in steps" :key="label">
          <span
            :class="[
              'flex h-6 w-6 items-center justify-center rounded-full typescale-label-md',
              step > index + 1
                ? 'bg-primary text-on-primary'
                : step === index + 1
                  ? 'bg-primary-container text-on-primary-container'
                  : 'bg-surface-container-highest text-on-surface-variant',
            ]"
          >
            {{ index + 1 }}
          </span>
          <span
            :class="[
              'typescale-label-lg',
              step === index + 1 ? 'text-on-surface' : 'text-on-surface-variant',
            ]"
          >
            {{ label }}
          </span>
          <MIcon
            v-if="index < steps.length - 1"
            name="chevron_right"
            :size="16"
            class="text-on-surface-variant"
          />
        </template>
      </div>

      <MProgressLinear :value="(step / steps.length) * 100" aria-label="上传步骤" />

      <MBanner v-if="step < 3" tone="info">
        仅用于学习交流 · 请勿上传涉密或侵权内容
      </MBanner>

      <MBanner
        v-if="pendingResumeSession && step < 3"
        tone="warning"
        title="检测到未完成的批量上传"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span>
            上次已上传
            {{ pendingResumeSession.tasks.filter((t) => t.status === 'done').length }} /
            {{ pendingResumeSession.tasks.length }} 个文件，可从断点位置继续上传。
          </span>
          <div class="flex items-center gap-1.5">
            <MButton variant="text" size="xs" @click="discardResumeSession">放弃</MButton>
            <MButton variant="tonal" size="xs" @click="resumeFromSession">继续续传</MButton>
          </div>
        </div>
      </MBanner>
    </div>

    <!-- 步骤 1：选择归属目录 -->
    <div v-if="step === 1" class="space-y-4">
      <div class="space-y-2">
        <span class="typescale-label-lg text-on-surface">资料分类</span>
        <MSegmentedButton
          v-model="uploadCategory"
          :items="categoryOptions"
          aria-label="选择资料分类"
          @update:model-value="showAddCollection = false; error = ''"
        />
      </div>

      <template v-if="uploadCategory === 'course'">
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <MSelect v-model="selectedCollege" label="学院" required :options="collegeOptions" />

        <div class="space-y-1.5">
          <MSelect v-model="majorId" label="专业" required :options="majorOptions" />
          <MButton variant="text" size="xs" icon="add" @click="showAddMajor = !showAddMajor; error = ''">
            找不到专业？新增一个
          </MButton>
        </div>
      </div>

      <div v-if="showAddMajor" class="space-y-3 rounded-xl border border-outline-variant/60 bg-surface-container-low p-4">
        <p class="typescale-title-sm text-on-surface">新增缺失专业</p>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <MTextField v-model="newMajorCollege" label="学院名称" placeholder="如：计算机科学与技术学院" />
          <MTextField v-model="newMajorName" label="专业名称" placeholder="如：软件工程" />
        </div>
        <div class="flex justify-end gap-2">
          <MButton variant="text" size="s" @click="showAddMajor = false">取消</MButton>
          <MButton variant="tonal" size="s" @click="addMajor">确认添加</MButton>
        </div>
      </div>

      <div class="space-y-2">
        <span class="typescale-label-lg text-on-surface">适用年级</span>
        <MSegmentedButton v-model="grade" :items="gradeOptions" />
      </div>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div class="space-y-1.5">
          <MSelect
            :model-value="selectedCourseId ?? ''"
            label="搜索 / 选择已有课程（可选）"
            :options="courseOptions"
            placeholder="搜索已有课程，或在右侧输入"
            empty-text="暂无已有课程，请在右侧直接输入"
            searchable
            remote-search
            :search-loading="searchingCourses"
            search-placeholder="输入关键词搜索已有课程..."
            clearable
            @update:model-value="onSelectCourse"
            @clear="onClearCourse"
            @search="onCourseDropdownSearch"
          />
          <MButton variant="text" size="xs" icon="add" @click="showAddCourse = !showAddCourse; error = ''">
            找不到课程？新增一个
          </MButton>
        </div>

        <div class="space-y-1.5">
          <MTextField
            :model-value="courseName"
            label="课程名称"
            required
            placeholder="输入课程名称，如：高等数学 A（上）"
            @update:model-value="onCourseNameInput"
          />
          <div v-if="courseNameSuggestions.length > 0" class="flex flex-wrap items-center gap-1.5">
            <span class="typescale-label-sm text-on-surface-variant">匹配课程：</span>
            <MChip
              v-for="sug in courseNameSuggestions"
              :key="sug.id"
              variant="suggestion"
              :label="sug.name"
              @click="onSelectCourse(sug.id)"
            />
          </div>
        </div>
      </div>

      <div v-if="showAddCourse" class="space-y-3 rounded-xl border border-outline-variant/60 bg-surface-container-low p-4">
        <p class="typescale-title-sm text-on-surface">新增课程到当前专业 / 年级</p>
        <div class="flex flex-col gap-3 sm:flex-row sm:items-end">
          <MTextField v-model="newCourseName" label="课程名称" placeholder="如：编译原理" class="flex-1" />
          <MButton variant="tonal" size="s" class="shrink-0 sm:mb-1" @click="addCourse">添加</MButton>
        </div>
      </div>

      <!-- 智能识别已有跨专业课程：支持直接关联免重复上传 -->
      <MBanner
        v-if="matchedExistingCourse"
        :tone="matchedCourseCoversSelectedMajor ? 'info' : 'warning'"
        :title="
          matchedCourseCoversSelectedMajor
            ? `课程「${matchedExistingCourse.name}」已关联当前专业`
            : `其他专业已有课程「${matchedExistingCourse.name}」`
        "
      >
        <div class="flex flex-wrap items-center justify-between gap-2.5">
          <span class="typescale-body-sm">
            <template v-if="matchedCourseCoversSelectedMajor">
              当前可见范围：<strong>{{ formatCourseShareLabel(matchedExistingCourse) }}</strong>
              <template v-if="matchedExistingCourse.material_count"> · 已有 {{ matchedExistingCourse.material_count }} 份资料</template>
              ，本次上传将自动归入该共享课程目录。
            </template>
            <template v-else>
              当前归属：<strong>{{ formatCourseShareLabel(matchedExistingCourse) }}</strong>
              <template v-if="matchedExistingCourse.material_count">（已有 {{ matchedExistingCourse.material_count }} 份资料）</template>。
              如果只是想让「{{ selectedMajorName }}」同学看到已有资料，可直接关联，无需重复上传！
            </template>
          </span>
          <MButton
            v-if="!matchedCourseCoversSelectedMajor && majorId"
            type="button"
            variant="tonal"
            size="xs"
            icon="link"
            :loading="linkingExistingCourse"
            @click="linkMatchedCourseToCurrentMajor(matchedExistingCourse.name, matchedExistingCourse.id)"
          >
            直接关联到「{{ selectedMajorName }}」（无需重传）
          </MButton>
        </div>
      </MBanner>

      <MBanner v-else-if="showGeneralCourseHint" tone="info">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="typescale-body-sm">
            「<strong>{{ courseName.trim() }}</strong>」通常是多专业公共基础课，设为共享后其他专业同学无需再重复上传。
          </span>
          <div class="flex flex-wrap items-center gap-1.5">
            <MButton type="button" variant="tonal" size="xs" @click="shareMode = 'all'">
              设为全校通用
            </MButton>
            <MButton
              v-if="sameCollegeMajors.length > 1"
              type="button"
              variant="text"
              size="xs"
              @click="shareMode = 'college'"
            >
              设为同学院共享
            </MButton>
          </div>
        </div>
      </MBanner>

      <!-- 课程适用专业 / 跨专业共享范围 -->
      <div class="space-y-2.5">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="typescale-label-lg text-on-surface">谁可以看到这门课程的资料？</span>
          <MTag :label="shareScopeSummaryText" tone="secondary" icon="school" />
        </div>
        <MSegmentedButton
          v-model="shareMode"
          :items="shareScopeOptions"
          density="compact"
          aria-label="选择课程共享范围"
        />
        <p v-if="shareMode === 'all' || isSelectedGeneralMajor" class="typescale-body-sm text-on-surface-variant">
          全校所有专业目录下都能直接看到这门课程和本次上传的资料，其他专业同学无需再上传一遍。
        </p>
        <p v-else-if="shareMode === 'college'" class="typescale-body-sm text-on-surface-variant">
          将自动同步到「{{ selectedCollege }}」全部 {{ sameCollegeMajors.length }} 个专业目录下：{{ sameCollegeMajors.map((m) => m.name).join('、') }}。
        </p>
        <MajorMultiPicker
          v-else-if="shareMode === 'shared'"
          v-model="sharedMajorIds"
          :majors="majors"
          :locked-major-ids="majorId ? [majorId] : []"
          :primary-college="selectedCollege"
        />
      </div>

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div class="space-y-1.5">
          <MSelect
            v-model="selectedCollectionId"
            label="加入个人合集（可选）"
            placeholder="暂不加入合集，或在个人空间整理"
            empty-text="你还没有创建过合集"
            searchable
            search-placeholder="搜索我的合集..."
            clearable
            :options="collectionOptions"
          />
          <MButton variant="text" size="xs" icon="create_new_folder" @click="showAddCollection = !showAddCollection; error = ''">
            新建一个个人合集
          </MButton>
        </div>

        <MSelect v-model="semester" label="学年学期（可选）" :options="semesterOptions" />
      </div>
      </template>

      <template v-else>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div class="space-y-1.5">
            <MSelect
              v-model="selectedPublicCollectionId"
              label="所属专业专题（公共）"
              required
              placeholder="请选择已有专业专题，或下方新建"
              empty-text="暂无专业专题，请先新建一个"
              searchable
              search-placeholder="搜索专业专题..."
              :options="publicCollectionOptions"
            />
            <MButton variant="text" size="xs" icon="create_new_folder" @click="showAddCollection = !showAddCollection; error = ''">
              没有合适专题？新建专业专题
            </MButton>
          </div>

          <MSelect
            v-model="selectedCollectionId"
            label="同时加入个人合集（可选）"
            placeholder="可选：同步收录到你的个人合集"
            empty-text="你还没有创建过个人合集"
            searchable
            search-placeholder="搜索我的个人合集..."
            clearable
            :options="collectionOptions"
          />
        </div>

        <MSelect v-model="semester" label="学年学期（可选）" :options="semesterOptions" />
      </template>

      <div v-if="showAddCollection" class="space-y-3 rounded-xl border border-outline-variant/60 bg-surface-container-low p-4">
        <p class="typescale-title-sm text-on-surface">
          {{ uploadCategory === 'major' ? '新建专业专题（公共可见、所有同学可投递）' : '快速新建个人合集' }}
        </p>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <MTextField
            v-model="newCollectionTitle"
            :label="uploadCategory === 'major' ? '专题名称' : '合集名称'"
            :placeholder="uploadCategory === 'major' ? '如：408 考研专业课 / 英语六级' : '如：高数上期末真题合集'"
            :maxlength="80"
          />
          <MTextField v-model="newCollectionDesc" label="简介（可选）" :placeholder="uploadCategory === 'major' ? '简单描述专题内容' : '简单描述合集内容'" :maxlength="500" />
        </div>
        <div class="flex justify-end gap-2">
          <MButton variant="text" size="s" :disabled="creatingCollection" @click="showAddCollection = false">取消</MButton>
          <MButton variant="tonal" size="s" :loading="creatingCollection" @click="createCollectionInline">创建并选中</MButton>
        </div>
      </div>

      <div class="space-y-2">
        <span class="typescale-label-lg text-on-surface">资料标签（最多 5 个，支持自定义）</span>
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

    <!-- 步骤 2：选择文件 -->
    <div v-else-if="step === 2" class="space-y-4">
      <div class="flex flex-wrap items-center gap-2 rounded-xl bg-surface-container-low px-4 py-3 typescale-body-sm text-on-surface-variant">
        <MIcon name="folder_open" :size="18" class="text-primary" />
        <span>上传目录：</span>
        <span v-if="uploadCategory === 'major'" class="font-medium text-on-surface">
          专业资料 · 专业专题「{{ selectedPublicCollectionTitle }}」<template v-if="selectedCollectionTitle"> · 个人合集「{{ selectedCollectionTitle }}」</template>
        </span>
        <template v-else>
          <span class="font-medium text-on-surface">
            {{ selectedCollege }} · {{ selectedMajorName }} · {{ gradeLabel(grade) }} · {{ courseName.trim() }}
            <template v-if="selectedCollectionTitle"> · 合集「{{ selectedCollectionTitle }}」</template>
          </span>
          <MTag :label="`可见：${shareScopeSummaryText}`" tone="secondary" />
        </template>
      </div>

      <MFileDropzone
        v-model:files="files"
        multiple
        :accept="ACCEPT"
        :max-size="MAX_SIZE"
        hint="支持一次选择多个文件（PDF / Office / 压缩包 / 图片），单文件最大 100MB"
      />

      <p v-if="checkingDuplicate" class="typescale-body-sm text-on-surface-variant">
        正在计算文件 SHA-256 指纹并检查重复资料...
      </p>

      <MBanner
        v-else-if="duplicateMatches.length > 0"
        tone="warning"
        title="检测到平台已有相同文件（SHA-256 匹配）"
      >
        <div class="space-y-2 typescale-body-sm">
          <p>为避免重复占用存储空间，你可以直接将已有课程关联到「{{ selectedMajorName }}」（无需再上传），或确认后继续上传：</p>
          <ul class="space-y-2 pl-1">
            <li
              v-for="entry in duplicateMatches"
              :key="entry.fileName"
              class="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-surface/60 px-2.5 py-1.5"
            >
              <div>
                <span class="font-medium">{{ entry.fileName }}</span>：与
                <span v-for="(m, idx) in entry.matches" :key="m.id">
                  《{{ m.title }}》（{{ m.major_name }} · {{ m.course_name }}）<template v-if="idx < entry.matches.length - 1">、</template>
                </span>
                相同
              </div>
              <MButton
                v-if="uploadCategory === 'course' && entry.matches[0] && entry.matches[0].major_id !== majorId"
                type="button"
                variant="tonal"
                size="xs"
                icon="link"
                :loading="linkingExistingCourse"
                @click="linkMatchedCourseToCurrentMajor(entry.matches[0].course_name, entry.matches[0].course_id, entry.fileName)"
              >
                直接关联「{{ entry.matches[0].course_name }}」免重传
              </MButton>
            </li>
          </ul>
        </div>
      </MBanner>
    </div>

    <!-- 步骤 3：上传进度 -->
    <div v-else class="space-y-4">
      <div class="rounded-xl bg-surface-container-low p-4">
        <p class="typescale-title-sm text-on-surface">
          共 {{ uploadTasks.length }} 个文件 · 已完成 {{ succeededCount }} 个
        </p>
        <p class="mt-1 typescale-body-sm text-on-surface-variant">
          <template v-if="uploadCategory === 'major'">
            专业资料 · 专业专题「{{ selectedPublicCollectionTitle }}」<template v-if="selectedCollectionTitle"> · 个人合集「{{ selectedCollectionTitle }}」</template>
          </template>
          <template v-else>
            {{ selectedMajorName }} · {{ gradeLabel(grade) }} · {{ courseName.trim() }} · 可见范围：{{ shareScopeSummaryText }}
          </template>
        </p>
      </div>

      <MProgressLinear
        variant="wavy"
        :value="progress"
        :indeterminate="uploading && progress === 0"
        aria-label="总上传进度"
      />
      <p class="typescale-body-md text-on-surface-variant">
        {{ done ? '全部上传完成，资料已发布' : uploading ? `正在上传… 总进度 ${progress}%` : '准备上传' }}
      </p>

      <ul class="max-h-52 space-y-2 overflow-y-auto overscroll-contain pr-1">
        <li
          v-for="task in uploadTasks"
          :key="fileKey(task.file)"
          class="flex items-center justify-between gap-3 rounded-xl border border-outline-variant/50 bg-surface-container px-3 py-2"
        >
          <div class="min-w-0 flex-1">
            <p class="truncate typescale-body-sm font-medium text-on-surface">{{ task.file.name }}</p>
            <p class="typescale-label-sm text-on-surface-variant">
              {{ formatBytes(task.file.size) }}
              <template v-if="task.status === 'uploading'"> · 上传中 {{ task.progress }}%</template>
              <template v-else-if="task.status === 'done'"> · 已发布</template>
              <template v-else-if="task.status === 'error'"> · {{ task.error }}</template>
            </p>
          </div>
          <MIcon
            :name="
              task.status === 'done'
                ? 'check_circle'
                : task.status === 'error'
                  ? 'error'
                  : 'schedule'
            "
            :size="18"
            :filled="task.status === 'done' || task.status === 'error'"
            :class="
              task.status === 'done'
                ? 'text-success'
                : task.status === 'error'
                  ? 'text-error'
                  : 'text-on-surface-variant'
            "
          />
        </li>
      </ul>

      <MBanner v-if="error" tone="error" title="部分或全部文件上传失败">{{ error }}</MBanner>
    </div>

    <template #actions>
      <MButton v-if="!done" variant="text" :disabled="uploading" @click="close">取消</MButton>

      <MButton
        v-if="step > 1 && !done"
        variant="tonal"
        :disabled="uploading"
        @click="step -= 1"
      >
        上一步
      </MButton>

      <MButton v-if="step === 1" variant="filled" :disabled="!step1Valid" @click="step = 2">
        下一步
      </MButton>

      <MButton
        v-else-if="step === 2"
        variant="filled"
        :disabled="files.length === 0"
        @click="submitUpload"
      >
        {{ files.length > 1 ? `开始上传 (${files.length} 个文件)` : '开始上传' }}
      </MButton>

      <MButton v-else-if="hasFailedTasks" variant="filled" :loading="uploading" @click="runTasks(true)">
        重试失败项
      </MButton>

      <MButton v-else-if="done" variant="filled" @click="close">完成</MButton>
    </template>
  </MDialog>
</template>
