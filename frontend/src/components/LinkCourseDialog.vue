<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { apiRequest } from '../api/client'
import {
  MBanner,
  MButton,
  MDialog,
  MEmptyState,
  MIcon,
  MLoadingIndicator,
  MSegmentedButton,
  MTag,
  useDebouncedFn,
  useSnackbar,
} from '../m3'
import { useAuthStore } from '../stores/auth'
import type { Course, Major } from '../types'
import { ACADEMIC_GRADES, formatCourseShareLabel, isCourseVisibleToMajor } from '../utils/catalog'

const props = defineProps<{
  open: boolean
  targetMajor: Major | null
  defaultGrade?: number | null
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  linked: [courseName: string]
}>()

const router = useRouter()
const auth = useAuthStore()
const snackbar = useSnackbar()

const search = ref('')
const loading = ref(false)
const courses = ref<Course[]>([])
const linkingKey = ref('')
const loadError = ref('')
const targetGrade = ref<number>(0)

const targetGradeOptions = [
  { value: 0, label: '跟随默认/通用' },
  ...ACADEMIC_GRADES,
]

async function loadAllCourses() {
  if (!props.open) return
  loading.value = true
  loadError.value = ''
  try {
    const params = new URLSearchParams({
      scope: 'all',
      only_materials: '1',
    })
    if (search.value.trim()) params.set('q', search.value.trim())
    const res = await apiRequest<{ items: Course[] }>(`/api/courses?${params.toString()}`)
    courses.value = res.items
  } catch (e) {
    loadError.value = (e as Error).message || '加载全校已有课程失败'
    courses.value = []
  } finally {
    loading.value = false
  }
}

const debouncedSearch = useDebouncedFn(() => {
  loadAllCourses()
}, 240)

watch(
  () => props.open,
  (open) => {
    if (!open) return
    search.value = ''
    targetGrade.value = props.defaultGrade && props.defaultGrade >= 1 && props.defaultGrade <= 4 ? props.defaultGrade : 0
    loadAllCourses()
  },
)

function onSearchInput(val: string) {
  search.value = val
  debouncedSearch.run()
}

const sortedCourses = computed(() => {
  const tid = props.targetMajor?.id
  return [...courses.value].sort((a, b) => {
    const aVis = isCourseVisibleToMajor(a, tid) ? 1 : 0
    const bVis = isCourseVisibleToMajor(b, tid) ? 1 : 0
    if (aVis !== bVis) return aVis - bVis
    return (b.material_count ?? 0) - (a.material_count ?? 0)
  })
})

async function linkCourse(course: Course) {
  if (!props.targetMajor) return
  if (!auth.isLoggedIn) {
    emit('update:open', false)
    router.push({ path: '/auth', query: { redirect: '/' } })
    return
  }
  if (!auth.canUpload) {
    snackbar.show(
      auth.user?.is_banned
        ? '你的账号已被禁言，暂无法关联课程'
        : '关联跨专业课程需要先完成校园身份认证，请前往设置页完成认证',
    )
    return
  }
  const key = `${course.id}:${course.name}`
  linkingKey.value = key
  try {
    await apiRequest('/api/courses/link-majors', {
      method: 'POST',
      body: JSON.stringify({
        course_id: course.id > 0 ? course.id : undefined,
        course_name: course.name,
        grade: targetGrade.value,
        share_scope: 'shared',
        shared_major_ids: [props.targetMajor.id],
      }),
    })
    snackbar.show(`已将「${course.name}」关联到「${props.targetMajor.name}」目录（无需重复上传）`)
    emit('linked', course.name)
    await loadAllCourses()
  } catch (e) {
    snackbar.error((e as Error).message || '关联课程失败')
  } finally {
    linkingKey.value = ''
  }
}
</script>

<template>
  <MDialog
    :open="open"
    size="lg"
    :title="targetMajor ? `关联全校已有课程到「${targetMajor.name}」` : '关联跨专业课程'"
    @update:open="emit('update:open', $event)"
  >
    <div class="space-y-4">
      <MBanner tone="info">
        如果其他专业的同学已经上传了同修课程的资料，无需重复上传文件——在此直接关联到「{{ targetMajor?.name ?? '当前专业' }}」目录，即可同步看到该课程的全部历史与后续资料。
      </MBanner>

      <div class="space-y-1.5">
        <span class="block typescale-label-md text-on-surface-variant">
          该课程在「{{ targetMajor?.name ?? '本专业' }}」的开课年级（用于区分跨专业不同学期）
        </span>
        <MSegmentedButton
          v-model="targetGrade"
          :items="targetGradeOptions"
          density="compact"
          aria-label="选择课程在本专业的适用年级"
        />
      </div>

      <MBanner v-if="auth.isLoggedIn && !auth.canUpload" tone="warning">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span>
            {{ auth.user?.is_banned ? '账号当前处于禁言状态，无法修改课程关联。' : '完成校园身份认证后即可将全校已有课程关联到本专业目录。' }}
          </span>
          <MButton
            v-if="!auth.user?.is_banned"
            variant="tonal"
            size="xs"
            @click="emit('update:open', false); router.push('/profile')"
          >
            前往认证
          </MButton>
        </div>
      </MBanner>

      <div
        class="flex h-11 cursor-text items-center gap-2.5 rounded-full border border-outline-variant/80 bg-surface-container-low px-4 transition-colors focus-within:border-primary"
        @click="($event.currentTarget as HTMLElement).querySelector('input')?.focus()"
      >
        <MIcon name="search" :size="18" class="shrink-0 select-none text-on-surface-variant" />
        <input
          :value="search"
          type="search"
          placeholder="搜索全校已有资料的课程名称，如：数据结构、高等数学、电路原理..."
          aria-label="搜索全校已有课程"
          autocorrect="off"
          autocapitalize="none"
          spellcheck="false"
          class="min-w-0 flex-1 bg-transparent typescale-body-md text-on-surface outline-none placeholder:select-none placeholder:text-on-surface-variant/65"
          @input="onSearchInput(($event.target as HTMLInputElement).value)"
        />
        <button
          v-if="search"
          type="button"
          aria-label="清空搜索"
          class="inline-flex h-6 w-6 cursor-pointer items-center justify-center rounded-full text-on-surface-variant hover:bg-on-surface/10"
          @click="onSearchInput('')"
        >
          <MIcon name="close" :size="16" />
        </button>
      </div>

      <MBanner v-if="loadError" tone="error">{{ loadError }}</MBanner>

      <div v-if="loading" class="flex flex-col items-center justify-center gap-2 py-10">
        <MLoadingIndicator :size="36" label="正在搜索课程..." />
        <p class="typescale-body-sm text-on-surface-variant">正在加载全校已有资料的课程...</p>
      </div>

      <MEmptyState
        v-else-if="sortedCourses.length === 0"
        icon="menu_book"
        title="没有找到匹配的已有课程"
        description="换个关键词试试，或直接点击顶部「上传资料」成为该课程首位分享者"
      />

      <ul v-else role="list" class="max-h-96 divide-y divide-outline-variant/40 overflow-y-auto overscroll-contain rounded-xl border border-outline-variant/50 bg-surface">
        <li
          v-for="course in sortedCourses"
          :key="`${course.id}-${course.name}`"
          class="flex flex-col gap-2.5 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
        >
          <div class="min-w-0 flex-1 space-y-1">
            <div class="flex flex-wrap items-center gap-2">
              <span class="typescale-title-sm font-medium text-on-surface">{{ course.name }}</span>
              <MTag
                :label="`${course.material_count ?? 0} 份资料`"
                tone="primary"
              />
              <MTag
                :label="formatCourseShareLabel(course)"
                :tone="course.share_scope === 'all' ? 'tertiary' : 'secondary'"
              />
            </div>
            <p
              v-if="course.shared_majors && course.shared_majors.length > 0 && course.share_scope !== 'all'"
              class="truncate typescale-body-sm text-on-surface-variant"
            >
              当前适用：{{ course.shared_majors.map((m) => m.name).join('、') }}
            </p>
            <p v-else-if="course.share_scope === 'all'" class="typescale-body-sm text-on-surface-variant">
              全校通用公共课程，所有专业目录均可直接查看
            </p>
          </div>

          <div class="shrink-0">
            <MTag
              v-if="isCourseVisibleToMajor(course, targetMajor?.id)"
              label="已在当前专业目录"
              tone="success"
              icon="check_circle"
            />
            <MButton
              v-else
              type="button"
              variant="tonal"
              size="s"
              icon="link"
              :loading="linkingKey === `${course.id}:${course.name}`"
              @click="linkCourse(course)"
            >
              {{ auth.isLoggedIn ? '关联到本专业' : '登录后关联' }}
            </MButton>
          </div>
        </li>
      </ul>
    </div>

    <template #actions="{ close }">
      <MButton type="button" variant="text" @click="close">关闭</MButton>
    </template>
  </MDialog>
</template>
