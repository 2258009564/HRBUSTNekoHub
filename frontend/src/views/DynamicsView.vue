<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiRequest } from '../api/client'
import DynamicCard from '../components/DynamicCard.vue'
import DynamicDetailPanel from '../components/DynamicDetailPanel.vue'
import InfiniteScrollFooter from '../components/InfiniteScrollFooter.vue'
import ReportDialog from '../components/ReportDialog.vue'
import ShareDialog from '../components/ShareDialog.vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll'
import {
  MBanner,
  MButton,
  MDialog,
  MEmptyState,
  MLoadingIndicator,
  isAbortError,
  useLatestRequest,
  useSnackbar,
} from '../m3'
import { useAuthStore } from '../stores/auth'
import type { DynamicPage, DynamicPostItem } from '../types'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const snackbar = useSnackbar()

const pageSize = 20

const items = ref<DynamicPostItem[]>([])
const total = ref(0)
const currentPage = ref(1)
const hasMore = ref(true)
const loading = ref(true)
const loadingMore = ref(false)
const loadError = ref('')
const loadMoreError = ref('')
const gridFooterRef = ref<InstanceType<typeof InfiniteScrollFooter> | null>(null)
const asideFooterRef = ref<InstanceType<typeof InfiniteScrollFooter> | null>(null)
const gridSentinelEl = computed(() => gridFooterRef.value?.sentinelRef ?? null)
const asideSentinelEl = computed(() => asideFooterRef.value?.sentinelRef ?? null)

// 详情状态（支持 /dynamics/:id 与兼容旧 ?dynamic=id）
const selectedDetail = ref<DynamicPostItem | null>(null)
const detailLoading = ref(false)
const leftListRef = ref<HTMLElement | null>(null)

// 删除 / 分享 / 举报状态
const deletingId = ref<number | null>(null)
const deletingBusy = ref(false)
const sharingPost = ref<DynamicPostItem | null>(null)
const reportingPost = ref<DynamicPostItem | null>(null)

// 从路由同步筛选参数（由顶栏控制）
const keyword = computed(() => (typeof route.query.q === 'string' ? route.query.q.trim() : ''))
const selectedTag = computed(() => (typeof route.query.tag === 'string' ? route.query.tag.trim() : ''))
const sortBy = computed<'latest' | 'hot'>(() => (route.query.sort === 'hot' ? 'hot' : 'latest'))

const selectedId = computed<number | null>(() => {
  const paramId = Number(route.params.id)
  if (Number.isInteger(paramId) && paramId > 0) return paramId
  const queryId = Number(route.query.dynamic)
  return Number.isInteger(queryId) && queryId > 0 ? queryId : null
})

const isDetailMode = computed(() => selectedId.value !== null)

// 选中动态时，将其置顶到左侧列表第一位并高亮
const orderedItems = computed(() => {
  if (!selectedId.value) return items.value
  const active =
    items.value.find((d) => d.id === selectedId.value) ?? selectedDetail.value
  if (!active) return items.value
  const rest = items.value.filter((d) => d.id !== active.id)
  return [active, ...rest]
})

const shareUrl = computed(() =>
  sharingPost.value
    ? `${window.location.origin}${window.location.pathname}#/dynamics/${sharingPost.value.id}`
    : '',
)

const latest = useLatestRequest()
let requestGen = 0
let loadMoreController: AbortController | null = null

function buildDynamicParams(targetPage: number): URLSearchParams {
  const params = new URLSearchParams({
    page: String(targetPage),
    page_size: String(pageSize),
    sort: sortBy.value,
  })
  if (keyword.value) params.set('q', keyword.value)
  if (selectedTag.value) params.set('tag', selectedTag.value)
  return params
}

async function loadDynamics() {
  requestGen += 1
  loadMoreController?.abort()
  loadMoreController = null
  loadingMore.value = false
  loadMoreError.value = ''
  currentPage.value = 1
  hasMore.value = true

  loading.value = true
  loadError.value = ''
  const params = buildDynamicParams(1)

  try {
    const res = await latest.run((signal) =>
      apiRequest<DynamicPage>(`/api/dynamics?${params.toString()}`, { signal }),
    )
    if (res === undefined) return
    items.value = res.items
    total.value = res.total
    hasMore.value = res.items.length >= pageSize && items.value.length < res.total
    loading.value = false
  } catch (e) {
    loading.value = false
    loadError.value = (e as Error).message || '加载校园动态失败'
  }
}

async function loadMoreDynamics() {
  if (loading.value || loadingMore.value || !hasMore.value) return
  const gen = requestGen
  const nextPage = currentPage.value + 1
  loadingMore.value = true
  loadMoreError.value = ''
  loadMoreController?.abort()
  const controller = new AbortController()
  loadMoreController = controller

  try {
    const params = buildDynamicParams(nextPage)
    const res = await apiRequest<DynamicPage>(`/api/dynamics?${params.toString()}`, {
      signal: controller.signal,
    })
    if (gen !== requestGen) return
    const existingIds = new Set(items.value.map((d) => d.id))
    const appended = res.items.filter((d) => !existingIds.has(d.id))
    if (appended.length > 0) {
      items.value = [...items.value, ...appended]
    }
    currentPage.value = nextPage
    total.value = res.total
    hasMore.value = res.items.length >= pageSize && items.value.length < res.total
  } catch (e) {
    if (isAbortError(e) || gen !== requestGen) return
    loadMoreError.value = (e as Error).message || '加载更多动态失败'
  } finally {
    if (gen === requestGen) {
      loadingMore.value = false
      loadMoreController = null
    }
  }
}

const infiniteEnabled = computed(
  () => !loading.value && !loadingMore.value && hasMore.value && !loadMoreError.value,
)

useInfiniteScroll({
  sentinelRef: gridSentinelEl,
  onLoadMore: loadMoreDynamics,
  enabled: infiniteEnabled,
})

useInfiniteScroll({
  sentinelRef: asideSentinelEl,
  onLoadMore: loadMoreDynamics,
  enabled: infiniteEnabled,
  root: leftListRef,
})

async function loadSelectedDetail(id: number) {
  const existing = items.value.find((d) => d.id === id)
  if (existing) {
    selectedDetail.value = existing
  }
  detailLoading.value = !existing
  try {
    const res = await apiRequest<{ item: DynamicPostItem }>(`/api/dynamics/${id}`)
    selectedDetail.value = res.item
  } catch {
    if (!existing) {
      selectedDetail.value = null
      snackbar.error('动态不存在或暂不可见')
      router.replace({ path: '/dynamics', query: route.query })
    }
  } finally {
    detailLoading.value = false
  }
}

watch(
  [keyword, selectedTag, sortBy],
  () => {
    document.getElementById('main-content')?.scrollTo({ top: 0 })
    void loadDynamics()
  },
)

watch(
  selectedId,
  async (id) => {
    if (id) {
      await loadSelectedDetail(id)
      await nextTick()
      leftListRef.value?.scrollTo({ top: 0, behavior: 'smooth' })
    } else {
      selectedDetail.value = null
    }
  },
  { immediate: true },
)

function openDetail(post: DynamicPostItem) {
  if (selectedId.value === post.id) return
  selectedDetail.value = post
  router.push({ path: `/dynamics/${post.id}`, query: route.query })
}

function closeDetail() {
  router.push({ path: '/dynamics', query: route.query })
}

function goToPublish() {
  if (!auth.isLoggedIn) {
    snackbar.show('请先登录后再发布动态')
    router.push({ path: '/auth', query: { redirect: '/dynamics/new' } })
    return
  }
  if (!auth.canUpload) {
    snackbar.error('完成校园认证且账号正常后方可发布校园动态')
    return
  }
  router.push('/dynamics/new')
}

function onDynamicUpdated(updated: DynamicPostItem) {
  items.value = items.value.map((d) => (d.id === updated.id ? updated : d))
  if (selectedDetail.value?.id === updated.id) {
    selectedDetail.value = updated
  }
}

async function confirmDeleteDynamic() {
  if (!deletingId.value || deletingBusy.value) return
  deletingBusy.value = true
  try {
    const deletedTarget = deletingId.value
    await apiRequest(`/api/dynamics/${deletedTarget}`, { method: 'DELETE' })
    items.value = items.value.filter((d) => d.id !== deletedTarget)
    total.value = Math.max(0, total.value - 1)
    deletingId.value = null
    snackbar.show('动态已删除')
    if (selectedId.value === deletedTarget) {
      selectedDetail.value = null
      router.replace({ path: '/dynamics', query: route.query })
    }
  } catch (e) {
    snackbar.error((e as Error).message || '删除动态失败')
  } finally {
    deletingBusy.value = false
  }
}

onMounted(() => {
  void loadDynamics()
})

onUnmounted(() => {
  loadMoreController?.abort()
  loadMoreController = null
})
</script>

<template>
  <div class="w-full px-4 py-5 sm:px-6">
    <!-- 加载 / 错误 / 空状态 -->
    <div v-if="loading && items.length === 0" class="flex justify-center py-20">
      <MLoadingIndicator :size="36" />
    </div>

    <MBanner v-else-if="loadError" tone="error" title="加载失败">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <span>{{ loadError }}</span>
        <MButton variant="tonal" size="xs" @click="loadDynamics">重试</MButton>
      </div>
    </MBanner>

    <MEmptyState
      v-else-if="!isDetailMode && orderedItems.length === 0"
      icon="dynamic_feed"
      title="暂无校园动态"
      description="还没有符合条件的校园动态，来发布第一条吧！"
      class="py-12"
    >
      <template #action>
        <MButton variant="filled" icon="edit" @click="goToPublish">发布动态</MButton>
      </template>
    </MEmptyState>

    <!-- 模式一：未进入详情 -> PC 自适应瀑布流（移动端单列，占满宽度） -->
    <template v-else-if="!isDetailMode">
      <div class="columns-1 gap-4 sm:columns-2 lg:columns-3 xl:columns-4 2xl:columns-5">
        <div
          v-for="post in orderedItems"
          :key="post.id"
          class="mb-4 break-inside-avoid"
        >
          <DynamicCard
            :post="post"
            clickable-card
            @select="openDetail"
            @open-comments="openDetail"
            @updated="onDynamicUpdated"
            @deleted="deletingId = $event"
            @share="sharingPost = $event"
            @report="reportingPost = $event"
          />
        </div>
      </div>

      <InfiniteScrollFooter
        ref="gridFooterRef"
        :has-more="hasMore"
        :loading-more="loadingMore"
        :has-items="orderedItems.length > 0"
        :error="loadMoreError"
        done-text="已加载全部动态"
        @retry="loadMoreDynamics"
      />
    </template>

    <!-- 模式二：进入动态详情 -> PC 左列表 + 右详情；移动端仅显示次级详情页 -->
    <div
      v-else
      class="grid grid-cols-1 gap-5 md:grid-cols-[360px_minmax(0,1fr)] lg:grid-cols-[420px_minmax(0,1fr)]"
    >
      <!-- 左侧列表（预留 p-1.5 防止选中态 ring-2 高亮边缘被滚动容器裁切；移动端详情态隐藏） -->
      <aside
        ref="leftListRef"
        class="-m-1.5 hidden space-y-3 p-1.5 md:block md:max-h-[calc(100dvh-7.5rem)] md:overflow-y-auto md:overscroll-contain"
      >
        <DynamicCard
          v-for="post in orderedItems"
          :key="post.id"
          :post="post"
          :highlighted="selectedId === post.id"
          clickable-card
          @select="openDetail"
          @open-comments="openDetail"
          @updated="onDynamicUpdated"
          @deleted="deletingId = $event"
          @share="sharingPost = $event"
          @report="reportingPost = $event"
        />

        <InfiniteScrollFooter
          ref="asideFooterRef"
          compact
          :has-more="hasMore"
          :loading-more="loadingMore"
          :has-items="orderedItems.length > 0"
          :error="loadMoreError"
          done-text="已加载全部动态"
          @retry="loadMoreDynamics"
        />
      </aside>

      <!-- 右侧详情（含底部内置评论区；移动端作为次级详情页独占） -->
      <section class="min-w-0 md:max-h-[calc(100dvh-7.5rem)] md:overflow-y-auto md:overscroll-contain md:pr-1">
        <div v-if="detailLoading && !selectedDetail" class="flex justify-center py-20">
          <MLoadingIndicator :size="36" />
        </div>

        <DynamicDetailPanel
          v-else-if="selectedDetail"
          :post="selectedDetail"
          :show-close="true"
          @close="closeDetail"
          @updated="onDynamicUpdated"
          @deleted="deletingId = $event"
          @share="sharingPost = $event"
          @report="reportingPost = $event"
        />
      </section>
    </div>

    <!-- 删除确认 -->
    <MDialog
      :open="deletingId !== null"
      title="确认删除动态"
      icon="delete_outline"
      size="sm"
      @update:open="(v) => { if (!v) deletingId = null }"
    >
      <p class="typescale-body-md text-on-surface-variant">
        删除后该动态及全部评论将不可恢复。
      </p>
      <template #actions>
        <MButton variant="text" :disabled="deletingBusy" @click="deletingId = null">取消</MButton>
        <MButton variant="filled" tone="error" :loading="deletingBusy" @click="confirmDeleteDynamic">
          确认删除
        </MButton>
      </template>
    </MDialog>

    <!-- 分享弹窗 -->
    <ShareDialog
      :open="Boolean(sharingPost)"
      title="分享校园动态"
      :subtitle="sharingPost?.content.slice(0, 60)"
      :url="shareUrl"
      :share-api-path="sharingPost ? `/api/dynamics/${sharingPost.id}/share` : ''"
      @update:open="(v) => { if (!v) sharingPost = null }"
      @shared="(cnt) => {
        if (sharingPost) {
          onDynamicUpdated({ ...sharingPost, share_count: cnt })
        }
      }"
    />

    <!-- 举报弹窗 -->
    <ReportDialog
      :dynamic="reportingPost"
      @close="reportingPost = null"
    />
  </div>
</template>
