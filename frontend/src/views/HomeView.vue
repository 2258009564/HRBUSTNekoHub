<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiRequest } from '../api/client'
import DeleteMaterialDialog from '../components/DeleteMaterialDialog.vue'
import ReportDialog from '../components/ReportDialog.vue'
import {
  MBanner,
  MButton,
  MCard,
  MChip,
  MEmptyState,
  MPagination,
  MSearchBar,
  MSkeleton,
  MStatusPill,
  MTag,
  useDebouncedFn,
  useLatestRequest,
  useSnackbar,
} from '../m3'
import { useAuthStore } from '../stores/auth'
import { useCatalogStore } from '../stores/catalog'
import type { Material, MaterialPage } from '../types'
import { downloadMaterialDirect } from '../utils/download'
import { formatBytes, gradeLabel } from '../utils/format'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const catalog = useCatalogStore()
const snackbar = useSnackbar()

const pageSize = 20

const materials = ref<Material[]>([])
const total = ref(0)
const loading = ref(true)
const loadError = ref('')
const reporting = ref<Material | null>(null)
const deleting = ref<Material | null>(null)
const downloadingId = ref<number | null>(null)
const searchInput = ref('')

/* ---------------------------------------------- 筛选条件以路由 query 为准 */
const college = computed(() => (typeof route.query.college === 'string' ? route.query.college : ''))
const majorId = computed(() => (route.query.major ? Number(route.query.major) : null))
const grade = computed(() => (route.query.grade !== undefined ? Number(route.query.grade) : null))
const keyword = computed(() => (typeof route.query.q === 'string' ? route.query.q : ''))
const page = computed(() => (route.query.page ? Math.max(1, Number(route.query.page)) : 1))
const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

const activeMajor = computed(() =>
  majorId.value ? catalog.majors.find((item) => item.id === majorId.value) ?? null : null,
)

const scopeTitle = computed(() => {
  if (activeMajor.value) return activeMajor.value.name
  if (college.value) return college.value
  return '全校学习资料'
})

const hasActiveFilters = computed(
  () => Boolean(majorId.value || college.value || grade.value !== null || keyword.value.trim()),
)

const grades = [
  { value: null, label: '全部年级' },
  { value: 1, label: '大一' },
  { value: 2, label: '大二' },
  { value: 3, label: '大三' },
  { value: 4, label: '大四' },
  { value: 0, label: '通用' },
]

function setQuery(patch: Record<string, string | number | null | undefined>) {
  const merged: Record<string, unknown> = { ...route.query, ...patch }
  const next: Record<string, string> = {}
  for (const [key, value] of Object.entries(merged)) {
    if (value === null || value === undefined || value === '') continue
    next[key] = String(value)
  }
  router.replace({ query: next })
}

/* ------------------------------------------------------------------ 数据 */
const latest = useLatestRequest()

async function loadMaterials() {
  loading.value = true
  loadError.value = ''
  const params = new URLSearchParams({ page: String(page.value), page_size: String(pageSize) })
  if (majorId.value) params.set('major_id', String(majorId.value))
  else if (college.value) params.set('college', college.value)
  if (grade.value !== null) params.set('grade', String(grade.value))
  if (keyword.value.trim()) params.set('q', keyword.value.trim())

  try {
    const res = await latest.run((signal) =>
      apiRequest<MaterialPage>(`/api/materials?${params.toString()}`, { signal }),
    )
    if (res === undefined) return
    materials.value = res.items
    total.value = res.total
    loading.value = false
  } catch (error) {
    loading.value = false
    loadError.value = (error as Error).message || '加载资料失败'
  }
}

/* ------------------------------------------------------------------ 交互 */
const debouncedSearch = useDebouncedFn(() => {
  setQuery({ q: searchInput.value.trim() || null, page: null })
}, 300)

function onSearchInput(value: string) {
  searchInput.value = value
  debouncedSearch.run()
}

function onSearchSubmit(value: string) {
  debouncedSearch.cancel()
  searchInput.value = value
  setQuery({ q: value.trim() || null, page: null })
}

function resetAllFilters() {
  debouncedSearch.cancel()
  searchInput.value = ''
  router.replace({ query: {} })
}

function selectGrade(value: number | null) {
  setQuery({ grade: grade.value === value ? null : value, page: null })
}

function goPage(next: number) {
  setQuery({ page: next > 1 ? next : null })
}

function openCatalogNav() {
  if (window.matchMedia('(min-width: 840px)').matches) {
    catalog.sidebarCollapsed = false
  } else {
    catalog.drawerOpen = true
  }
}

async function handleDownload(item: Material) {
  if (!auth.isLoggedIn) {
    snackbar.show('游客可浏览目录，登录后即可免费下载资料')
    router.push({ path: '/auth', query: { redirect: route.fullPath } })
    return
  }
  if (downloadingId.value === item.id) return
  downloadingId.value = item.id
  try {
    await downloadMaterialDirect(item.id)
    item.download_count += 1
  } catch (error) {
    snackbar.error((error as Error).message || '获取下载链接失败')
  } finally {
    downloadingId.value = null
  }
}

function isOwner(item: Material): boolean {
  return !!auth.user && item.uploader_id === auth.user.id
}

function handleReport(item: Material) {
  if (!auth.isLoggedIn) {
    snackbar.show('请先登录后再提交举报')
    router.push({ path: '/auth', query: { redirect: route.fullPath } })
    return
  }
  reporting.value = item
}

watch(
  () => keyword.value,
  (next) => {
    if (next !== searchInput.value) searchInput.value = next
  },
)

watch(
  () => route.fullPath,
  () => {
    loadMaterials()
  },
)

watch(
  () => catalog.uploadSeq,
  () => {
    loadMaterials()
  },
)

onMounted(async () => {
  searchInput.value = keyword.value
  await Promise.all([catalog.loadMajors(), loadMaterials()])
})
</script>

<template>
  <div class="w-full space-y-5 px-4 py-5 sm:px-6 lg:px-8">
    <div class="space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex min-w-0 flex-wrap items-baseline gap-x-3 gap-y-1">
          <h1 class="typescale-headline-sm text-on-surface">{{ scopeTitle }}</h1>
          <span
            v-if="activeMajor"
            class="typescale-body-sm text-on-surface-variant"
          >
            {{ activeMajor.college }}
          </span>
          <MButton
            v-if="hasActiveFilters"
            variant="text"
            size="xs"
            icon="close"
            @click="resetAllFilters"
          >
            清除筛选
          </MButton>
        </div>

        <p class="typescale-body-sm tabular-nums text-on-surface-variant">
          共 {{ total }} 份资料
        </p>
      </div>

      <div class="flex flex-col gap-3 xl:flex-row xl:items-center">
        <MSearchBar
          class="min-w-0 flex-1"
          :model-value="searchInput"
          placeholder="搜索资料名称、课程名称（如：高数、数据结构）..."
          :loading="loading"
          @update:model-value="onSearchInput"
          @submit="onSearchSubmit"
        />

        <div class="flex flex-wrap items-center gap-2">
          <MButton
            variant="tonal"
            size="s"
            icon="filter_list"
            :class="catalog.sidebarCollapsed ? '' : 'md:hidden'"
            @click="openCatalogNav"
          >
            专业目录
          </MButton>

          <MChip
            v-for="item in grades"
            :key="String(item.value)"
            variant="filter"
            :label="item.label"
            :selected="grade === item.value"
            @update:selected="selectGrade(item.value)"
          />
        </div>
      </div>
    </div>

    <MBanner v-if="loadError" tone="error" title="加载资料失败">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ loadError }}</span>
        <MButton variant="tonal" size="xs" @click="loadMaterials">重新加载</MButton>
      </div>
    </MBanner>

    <div
      v-if="loading"
      class="grid gap-4 [grid-template-columns:repeat(auto-fill,minmax(min(100%,380px),1fr))]"
    >
      <MCard v-for="index in 6" :key="index" variant="outlined">
        <MSkeleton variant="text" :lines="4" />
      </MCard>
    </div>

    <MEmptyState
      v-else-if="!loadError && materials.length === 0"
      icon="folder_open"
      title="当前筛选条件下暂无资料"
      description="试试切换专业或年级，或成为第一个分享该课程资料的同学"
    >
      <template #actions>
        <MButton v-if="hasActiveFilters" variant="tonal" @click="resetAllFilters">
          查看全部资料
        </MButton>
        <MButton variant="filled" icon="upload" @click="catalog.requestUpload()">
          上传资料
        </MButton>
      </template>
    </MEmptyState>

    <div
      v-else-if="materials.length > 0"
      class="grid gap-4 [grid-template-columns:repeat(auto-fill,minmax(min(100%,380px),1fr))]"
    >
      <MCard
        v-for="item in materials"
        :key="item.id"
        variant="outlined"
        class="flex h-full flex-col transition-[box-shadow,border-color] spring-effects-fast hover:border-outline hover:shadow-xs"
      >
        <div class="flex items-start gap-2.5">
          <MTag
            :label="(item.file_ext || 'file').toUpperCase()"
            tone="primary"
            class="mt-0.5 shrink-0"
          />
          <h2 class="min-w-0 flex-1 line-clamp-2 typescale-title-md text-on-surface">
            {{ item.title }}
          </h2>
        </div>

        <p
          v-if="item.description"
          class="mt-2.5 line-clamp-2 typescale-body-md text-on-surface-variant"
        >
          {{ item.description }}
        </p>

        <div class="mt-3 flex flex-wrap items-center gap-x-2 gap-y-1 typescale-body-sm text-on-surface-variant">
          <span class="font-medium text-on-surface">{{ item.major_name }}</span>
          <span aria-hidden="true">·</span>
          <span>{{ gradeLabel(item.grade) }}</span>
          <span aria-hidden="true">·</span>
          <span>{{ item.course_name }}</span>
          <span aria-hidden="true">·</span>
          <span>{{ formatBytes(item.file_size) }}</span>
          <span aria-hidden="true">·</span>
          <span class="tabular-nums">{{ item.download_count }} 次下载</span>
        </div>

        <div class="mt-auto pt-4">
          <div class="flex flex-wrap items-center justify-between gap-2 border-t border-outline-variant/40 pt-3">
            <div class="flex min-w-0 items-center gap-2 typescale-body-sm text-on-surface-variant">
              <span class="truncate">{{ item.uploader_nickname }}</span>
              <MStatusPill :badge="item.uploader_badge_kind" :label="item.uploader_badge" />
            </div>

            <div class="flex shrink-0 items-center gap-1.5">
              <MButton
                v-if="isOwner(item)"
                variant="text"
                size="xs"
                icon="delete"
                tone="error"
                @click="deleting = item"
              >
                删除
              </MButton>
              <MButton
                v-else
                variant="text"
                size="xs"
                icon="flag"
                tone="error"
                @click="handleReport(item)"
              >
                举报
              </MButton>
              <MButton
                variant="filled"
                size="s"
                icon="download"
                :loading="downloadingId === item.id"
                @click="handleDownload(item)"
              >
                {{ auth.isLoggedIn ? '下载资料' : '登录后下载' }}
              </MButton>
            </div>
          </div>
        </div>
      </MCard>
    </div>

    <MPagination
      v-if="pageCount > 1"
      :page="page"
      :page-count="pageCount"
      @update:page="goPage"
    />

    <ReportDialog
      :material="reporting"
      @close="reporting = null"
      @submitted="snackbar.show('举报已提交，管理员将尽快核查处理')"
    />

    <DeleteMaterialDialog
      :material="deleting"
      @close="deleting = null"
    />
  </div>
</template>
