<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiRequest, resolveApiUrl } from '../api/client'
import CommentSheet from '../components/CommentSheet.vue'
import DeleteMaterialDialog from '../components/DeleteMaterialDialog.vue'
import PreviewDialog from '../components/PreviewDialog.vue'
import ReportDialog from '../components/ReportDialog.vue'
import ShareDialog from '../components/ShareDialog.vue'
import {
  MAvatar,
  MBanner,
  MButton,
  MCard,
  MChip,
  MEmptyState,
  MIconButton,
  MPagination,
  MSearchBar,
  MSegmentedButton,
  MSelect,
  MSkeleton,
  MStatusPill,
  MTag,
  useDebouncedFn,
  useLatestRequest,
  useSnackbar,
} from '../m3'
import { useAuthStore } from '../stores/auth'
import { useCatalogStore } from '../stores/catalog'
import type { CommentItem, Material, MaterialPage } from '../types'
import { downloadMaterialDirect } from '../utils/download'
import { canPreviewExt, formatBytes, gradeLabel, MATERIAL_TAGS, SEMESTER_OPTIONS } from '../utils/format'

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
const previewTarget = ref<Material | null>(null)
const commentTarget = ref<Material | null>(null)
const highlightCommentId = ref<number | null>(null)
const shareTarget = ref<{
  title: string
  subtitle?: string
  url: string
  shareApiPath: string
  onShared: (count: number) => void
} | null>(null)
const searchInput = ref('')

function parseOptionalInt(raw: unknown): number | null {
  if (typeof raw !== 'string' || raw.trim() === '') return null
  const num = Number(raw)
  return Number.isInteger(num) ? num : null
}

/* ---------------------------------------------- 筛选条件以路由 query 为准 */
const college = computed(() => (typeof route.query.college === 'string' ? route.query.college : ''))
const majorId = computed(() => {
  const n = parseOptionalInt(route.query.major)
  return n !== null && n > 0 ? n : null
})
const grade = computed(() => {
  const n = parseOptionalInt(route.query.grade)
  return n !== null && n >= 0 && n <= 4 ? n : null
})
const keyword = computed(() => (typeof route.query.q === 'string' ? route.query.q : ''))
const activeTag = computed(() => (typeof route.query.tag === 'string' ? route.query.tag : ''))
const activeSemester = computed(() => (typeof route.query.semester === 'string' ? route.query.semester : ''))
const sortBy = computed(() => {
  const s = typeof route.query.sort === 'string' ? route.query.sort : 'latest'
  return s === 'hot' || s === 'likes' ? s : 'latest'
})
const page = computed(() => {
  const n = parseOptionalInt(route.query.page)
  return n !== null && n >= 1 ? n : 1
})
const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

const sortOptions = [
  { value: 'latest', label: '最新' },
  { value: 'hot', label: '最热下载' },
  { value: 'likes', label: '最多点赞' },
]

const semesterFilterOptions = [
  { value: '', label: '全部学期' },
  ...SEMESTER_OPTIONS.filter((s) => s !== '通用').map((s) => ({ value: s, label: s })),
]

const activeMajor = computed(() =>
  majorId.value ? catalog.majors.find((item) => item.id === majorId.value) ?? null : null,
)

const scopeTitle = computed(() => {
  if (activeMajor.value) return activeMajor.value.name
  if (college.value) return college.value
  return '全校学习资料'
})

const hasActiveFilters = computed(
  () => Boolean(majorId.value || college.value || grade.value !== null || keyword.value.trim() || activeTag.value || activeSemester.value),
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
  if (activeTag.value) params.set('tag', activeTag.value)
  if (activeSemester.value) params.set('semester', activeSemester.value)
  if (sortBy.value !== 'latest') params.set('sort', sortBy.value)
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

function handlePreview(item: Material) {
  if (!auth.isLoggedIn) {
    snackbar.show('登录后即可在线预览资料')
    router.push({ path: '/auth', query: { redirect: route.fullPath } })
    return
  }
  previewTarget.value = item
}

async function handleToggleLike(item: Material) {
  if (!auth.isLoggedIn) {
    snackbar.show('登录后即可点赞资料')
    router.push({ path: '/auth', query: { redirect: route.fullPath } })
    return
  }
  try {
    const res = await apiRequest<{ liked: boolean; like_count: number }>(
      `/api/materials/${item.id}/like`,
      { method: 'POST' },
    )
    item.liked_by_me = res.liked
    item.like_count = res.like_count
  } catch (e) {
    snackbar.error((e as Error).message || '点赞失败')
  }
}

async function handleToggleFavorite(item: Material) {
  if (!auth.isLoggedIn) {
    snackbar.show('登录后即可收藏资料')
    router.push({ path: '/auth', query: { redirect: route.fullPath } })
    return
  }
  try {
    const res = await apiRequest<{ favorited: boolean; favorite_count: number }>(
      `/api/materials/${item.id}/favorite`,
      { method: 'POST' },
    )
    item.favorited_by_me = res.favorited
    item.favorite_count = res.favorite_count
    snackbar.show(res.favorited ? '已加入我的收藏' : '已取消收藏')
  } catch (e) {
    snackbar.error((e as Error).message || '收藏失败')
  }
}

function openComments(item: Material, commentId: number | null = null) {
  highlightCommentId.value = commentId
  commentTarget.value = item
}

function openMaterialShare(item: Material) {
  const url = `${window.location.origin}${window.location.pathname}#/?material=${item.id}`
  shareTarget.value = {
    title: item.title,
    subtitle: `${item.major_name} · ${item.course_name}`,
    url,
    shareApiPath: `/api/materials/${item.id}/share`,
    onShared: (count) => {
      item.share_count = count
    },
  }
}

function openCommentShare(comment: CommentItem) {
  const url = `${window.location.origin}${window.location.pathname}#/?material=${comment.material_id}&comment=${comment.id}`
  shareTarget.value = {
    title: `来自 ${comment.user_nickname} 的评论`,
    subtitle: comment.content.slice(0, 80),
    url,
    shareApiPath: `/api/comments/${comment.id}/share`,
    onShared: (count) => {
      comment.share_count = count
    },
  }
}

function onCommentCountChanged(materialId: number, delta: number) {
  const target = materials.value.find((m) => m.id === materialId)
  if (target) {
    target.comment_count = Math.max(0, target.comment_count + delta)
  }
}

async function syncDeepLinkComment() {
  const matId = parseOptionalInt(route.query.material)
  const cmtId = parseOptionalInt(route.query.comment)
  if (!matId) return
  let found = materials.value.find((m) => m.id === matId) ?? null
  if (!found) {
    try {
      const res = await apiRequest<{ item: Material }>(`/api/materials/${matId}`)
      found = res.item
    } catch {
      return
    }
  }
  if (found) {
    openComments(found, cmtId)
  }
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
  await syncDeepLinkComment()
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

      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-1.5">
          <MChip
            v-for="tag in MATERIAL_TAGS"
            :key="tag"
            variant="filter"
            :label="tag"
            :selected="activeTag === tag"
            @update:selected="setQuery({ tag: activeTag === tag ? null : tag, page: null })"
          />
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <div class="w-36">
            <MSelect
              :model-value="activeSemester"
              :options="semesterFilterOptions"
              aria-label="按学期筛选"
              @update:model-value="setQuery({ semester: $event ? String($event) : null, page: null })"
            />
          </div>
          <MSegmentedButton
            :model-value="sortBy"
            :items="sortOptions"
            density="compact"
            @update:model-value="setQuery({ sort: $event === 'latest' ? null : String($event), page: null })"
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
          <template v-if="item.semester">
            <span aria-hidden="true">·</span>
            <span>{{ item.semester }}</span>
          </template>
        </div>

        <div v-if="item.tags && item.tags.length > 0" class="mt-2.5 flex flex-wrap gap-1.5">
          <MTag v-for="tag in item.tags" :key="tag" :label="tag" tone="neutral" />
        </div>

        <div class="mt-auto pt-4 space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-1 rounded-xl bg-surface-container-low px-2 py-1">
            <MButton
              variant="text"
              size="xs"
              :icon="item.liked_by_me ? 'favorite' : 'favorite_border'"
              :class="item.liked_by_me ? 'text-error' : ''"
              @click="handleToggleLike(item)"
            >
              {{ item.like_count }}
            </MButton>
            <MButton
              variant="text"
              size="xs"
              icon="chat_bubble_outline"
              @click="openComments(item)"
            >
              {{ item.comment_count }}
            </MButton>
            <MButton
              variant="text"
              size="xs"
              :icon="item.favorited_by_me ? 'bookmark' : 'bookmark_border'"
              :class="item.favorited_by_me ? 'text-primary' : ''"
              @click="handleToggleFavorite(item)"
            >
              {{ item.favorite_count }}
            </MButton>
            <MButton
              variant="text"
              size="xs"
              icon="share"
              @click="openMaterialShare(item)"
            >
              {{ item.share_count }}
            </MButton>
            <MIconButton
              v-if="canPreviewExt(item.file_ext)"
              icon="visibility"
              size="s"
              aria-label="在线预览"
              @click="handlePreview(item)"
            />
          </div>

          <div class="flex flex-wrap items-center justify-between gap-2 border-t border-outline-variant/40 pt-3">
            <div class="flex min-w-0 items-center gap-2 typescale-body-sm text-on-surface-variant">
              <MAvatar
                :src="resolveApiUrl(item.uploader_avatar_url)"
                :name="item.uploader_nickname"
                size="s"
                class="!h-6 !w-6 !typescale-label-sm"
              />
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

    <PreviewDialog
      :open="!!previewTarget"
      :material="previewTarget"
      @update:open="!$event && (previewTarget = null)"
      @download="handleDownload($event)"
    />

    <CommentSheet
      :open="!!commentTarget"
      :material="commentTarget"
      :highlight-comment-id="highlightCommentId"
      @update:open="!$event && (commentTarget = null)"
      @comment-count-changed="onCommentCountChanged"
      @share-comment="openCommentShare"
    />

    <ShareDialog
      :open="!!shareTarget"
      :title="shareTarget?.title || ''"
      :subtitle="shareTarget?.subtitle"
      :url="shareTarget?.url || ''"
      :share-api-path="shareTarget?.shareApiPath || ''"
      @update:open="!$event && (shareTarget = null)"
      @shared="shareTarget?.onShared($event)"
    />
  </div>
</template>
