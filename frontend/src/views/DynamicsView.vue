<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiRequest } from '../api/client'
import DynamicCard from '../components/DynamicCard.vue'
import ReportDialog from '../components/ReportDialog.vue'
import ShareDialog from '../components/ShareDialog.vue'
import {
  MBanner,
  MButton,
  MCard,
  MChip,
  MDialog,
  MEmptyState,
  MLoadingIndicator,
  MPagination,
  MSegmentedButton,
  MSelect,
  MTextarea,
  MTextField,
  useDebouncedFn,
  useSnackbar,
} from '../m3'
import { useAuthStore } from '../stores/auth'
import { useCatalogStore } from '../stores/catalog'
import type { DynamicPage, DynamicPostItem, Material, MaterialPage } from '../types'
import { DYNAMIC_TAGS } from '../utils/format'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const catalog = useCatalogStore()
const snackbar = useSnackbar()

const pageSize = 15

const items = ref<DynamicPostItem[]>([])
const total = ref(0)
const loading = ref(true)
const loadError = ref('')

// 筛选与排序
const searchDraft = ref('')
const keyword = ref('')
const selectedTag = ref('')
const selectedMajorId = ref<string>('')
const sortBy = ref<'latest' | 'hot'>('latest')
const page = ref(1)

// 单条深链接高亮
const highlightDynamic = ref<DynamicPostItem | null>(null)
const highlightId = computed(() => {
  const n = Number(route.query.dynamic)
  return Number.isInteger(n) && n > 0 ? n : null
})

// 发布新动态表单
const composerOpen = ref(false)
const content = ref('')
const formMajorId = ref<string>('')
const formCourseName = ref('')
const formTags = ref<string[]>([])
const formSubmitting = ref(false)
const formError = ref('')

// 关联资料搜索选择
const materialQuery = ref('')
const materialCandidates = ref<Material[]>([])
const materialSearching = ref(false)
const selectedMaterial = ref<Material | null>(null)

// 删除 / 分享 / 举报状态
const deletingId = ref<number | null>(null)
const deletingBusy = ref(false)
const sharingPost = ref<DynamicPostItem | null>(null)
const reportingPost = ref<DynamicPostItem | null>(null)

const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

const majorFilterOptions = computed(() => [
  { value: '', label: '全部专业' },
  ...catalog.majors.map((m) => ({ value: String(m.id), label: `${m.college} · ${m.name}` })),
])

const formMajorOptions = computed(() => [
  { value: '', label: '不限专业（全校可见）' },
  ...catalog.majors.map((m) => ({ value: String(m.id), label: `${m.college} · ${m.name}` })),
])

const displayItems = computed(() => {
  if (!highlightDynamic.value) return items.value
  const rest = items.value.filter((d) => d.id !== highlightDynamic.value!.id)
  return [highlightDynamic.value, ...rest]
})

const shareUrl = computed(() =>
  sharingPost.value
    ? `${window.location.origin}${window.location.pathname}#/dynamics?dynamic=${sharingPost.value.id}`
    : '',
)

async function loadDynamics() {
  loading.value = true
  loadError.value = ''
  const params = new URLSearchParams({
    page: String(page.value),
    page_size: String(pageSize),
    sort: sortBy.value,
  })
  if (keyword.value.trim()) params.set('q', keyword.value.trim())
  if (selectedTag.value) params.set('tag', selectedTag.value)
  if (selectedMajorId.value) params.set('major_id', selectedMajorId.value)

  try {
    const res = await apiRequest<DynamicPage>(`/api/dynamics?${params.toString()}`)
    items.value = res.items
    total.value = res.total
  } catch (e) {
    loadError.value = (e as Error).message || '加载校园动态失败'
  } finally {
    loading.value = false
  }
}

async function loadHighlightedDynamic() {
  if (!highlightId.value) {
    highlightDynamic.value = null
    return
  }
  try {
    const res = await apiRequest<{ item: DynamicPostItem }>(`/api/dynamics/${highlightId.value}`)
    highlightDynamic.value = res.item
  } catch {
    highlightDynamic.value = null
  }
}

const debouncedFeedSearch = useDebouncedFn(() => {
  keyword.value = searchDraft.value
  page.value = 1
  void loadDynamics()
}, 300)

function onFeedSearchInput(val: string) {
  searchDraft.value = val
  debouncedFeedSearch.run()
}

function toggleTagFilter(tag: string) {
  selectedTag.value = selectedTag.value === tag ? '' : tag
  page.value = 1
  void loadDynamics()
}

watch([selectedMajorId, sortBy], () => {
  page.value = 1
  void loadDynamics()
})

watch(page, () => {
  void loadDynamics()
})

watch(highlightId, () => {
  void loadHighlightedDynamic()
}, { immediate: true })

const debouncedMaterialSearch = useDebouncedFn(async () => {
  const q = materialQuery.value.trim()
  if (!q) {
    materialCandidates.value = []
    return
  }
  materialSearching.value = true
  try {
    const res = await apiRequest<MaterialPage>(
      `/api/materials?q=${encodeURIComponent(q)}&page=1&page_size=6`,
    )
    materialCandidates.value = res.items
  } catch {
    materialCandidates.value = []
  } finally {
    materialSearching.value = false
  }
}, 280)

function onMaterialQueryInput(val: string) {
  materialQuery.value = val
  debouncedMaterialSearch.run()
}

function toggleFormTag(tag: string) {
  if (formTags.value.includes(tag)) {
    formTags.value = formTags.value.filter((t) => t !== tag)
  } else if (formTags.value.length < 5) {
    formTags.value = [...formTags.value, tag]
  } else {
    snackbar.show('每条动态最多选择 5 个标签')
  }
}

function openComposer() {
  if (!auth.isLoggedIn) {
    snackbar.show('请先登录后再发布动态')
    router.push({ path: '/auth', query: { redirect: route.fullPath } })
    return
  }
  if (!auth.canUpload) {
    snackbar.error('完成校园认证且账号正常后方可发布校园动态')
    return
  }
  if (!formMajorId.value && auth.user?.major_id) {
    formMajorId.value = String(auth.user.major_id)
  }
  composerOpen.value = !composerOpen.value
}

async function submitDynamic() {
  const text = content.value.trim()
  if (!text) {
    formError.value = '请输入动态正文内容'
    return
  }
  formSubmitting.value = true
  formError.value = ''
  try {
    const res = await apiRequest<{ item: DynamicPostItem }>('/api/dynamics', {
      method: 'POST',
      body: JSON.stringify({
        content: text,
        major_id: formMajorId.value ? Number(formMajorId.value) : undefined,
        course_name: formCourseName.value.trim() || undefined,
        material_id: selectedMaterial.value?.id || undefined,
        tags: formTags.value,
      }),
    })
    content.value = ''
    formCourseName.value = ''
    formTags.value = []
    selectedMaterial.value = null
    materialQuery.value = ''
    materialCandidates.value = []
    composerOpen.value = false

    if (res.item.status === 'active') {
      items.value = [res.item, ...items.value]
      total.value += 1
      snackbar.show('校园动态已发布')
    } else {
      snackbar.show('动态已发布，审核通过前暂仅自己可见（可在个人空间「我的动态」查看）')
    }
  } catch (e) {
    formError.value = (e as Error).message || '发布动态失败'
  } finally {
    formSubmitting.value = false
  }
}

function onDynamicUpdated(updated: DynamicPostItem) {
  items.value = items.value.map((d) => (d.id === updated.id ? updated : d))
  if (highlightDynamic.value?.id === updated.id) {
    highlightDynamic.value = updated
  }
}

async function confirmDeleteDynamic() {
  if (!deletingId.value || deletingBusy.value) return
  deletingBusy.value = true
  try {
    await apiRequest(`/api/dynamics/${deletingId.value}`, { method: 'DELETE' })
    items.value = items.value.filter((d) => d.id !== deletingId.value)
    if (highlightDynamic.value?.id === deletingId.value) {
      highlightDynamic.value = null
    }
    total.value = Math.max(0, total.value - 1)
    deletingId.value = null
    snackbar.show('动态已删除')
  } catch (e) {
    snackbar.error((e as Error).message || '删除动态失败')
  } finally {
    deletingBusy.value = false
  }
}

onMounted(async () => {
  await catalog.loadMajors()
  await loadDynamics()
})
</script>

<template>
  <div class="mx-auto max-w-4xl space-y-5 px-4 py-6 sm:px-6">
    <!-- 顶部标题与发布按钮 -->
    <header class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="typescale-headline-sm font-semibold text-on-surface">校园动态</h1>
        <p class="mt-0.5 typescale-body-sm text-on-surface-variant">
          交流课程学习经验、寻资料求助、期末冲刺情报或资料勘误提醒
        </p>
      </div>

      <div class="flex items-center gap-2">
        <MButton
          v-if="auth.isLoggedIn"
          variant="tonal"
          size="s"
          icon="dynamic_feed"
          @click="router.push({ path: '/space', query: { tab: 'dynamics' } })"
        >
          我的动态
        </MButton>
        <MButton
          variant="filled"
          size="s"
          :icon="composerOpen ? 'close' : 'edit'"
          @click="openComposer"
        >
          {{ composerOpen ? '收起发布' : '发布动态' }}
        </MButton>
      </div>
    </header>

    <!-- 发布校园动态卡片 -->
    <MCard v-if="composerOpen" variant="outlined" padding="md" class="space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="typescale-title-md font-medium text-on-surface">发表校园动态</h2>
        <span class="typescale-label-sm text-on-surface-variant">{{ content.length }} / 1500</span>
      </div>

      <MTextarea
        v-model="content"
        :rows="4"
        :maxlength="1500"
        placeholder="聊聊课程老师重点、考前复习建议，或者附带一份站内资料链接帮助同学..."
      />

      <!-- 标签选择 -->
      <div class="space-y-1.5">
        <span class="block typescale-label-md text-on-surface-variant">话题标签（可选，最多 5 个）</span>
        <div class="flex flex-wrap gap-1.5">
          <MChip
            v-for="tag in DYNAMIC_TAGS"
            :key="tag"
            variant="filter"
            :label="tag"
            :selected="formTags.includes(tag)"
            @update:selected="toggleFormTag(tag)"
          />
        </div>
      </div>

      <!-- 关联专业与课程 -->
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <MSelect
          v-model="formMajorId"
          label="关联专业（可选）"
          :options="formMajorOptions"
          searchable
          search-placeholder="搜索专业..."
        />
        <MTextField
          v-model="formCourseName"
          label="关联课程（可选）"
          :maxlength="80"
          placeholder="如：数据结构、高等数学 A"
        />
      </div>

      <!-- 关联资料选择器 -->
      <div class="space-y-2 rounded-xl bg-surface-container-low p-3.5">
        <div class="flex items-center justify-between gap-2">
          <span class="typescale-label-md font-medium text-on-surface">附带站内资料（可选）</span>
          <MButton
            v-if="selectedMaterial"
            variant="text"
            size="xs"
            tone="error"
            icon="close"
            @click="selectedMaterial = null"
          >
            移除关联
          </MButton>
        </div>

        <div
          v-if="selectedMaterial"
          class="flex items-center justify-between gap-2 rounded-lg border border-primary/40 bg-primary-container/20 px-3 py-2"
        >
          <div class="min-w-0">
            <p class="truncate typescale-label-lg font-medium text-on-surface">
              {{ selectedMaterial.title }}
            </p>
            <p class="truncate typescale-label-sm text-on-surface-variant">
              {{ selectedMaterial.major_name }} · {{ selectedMaterial.course_name }}
            </p>
          </div>
        </div>

        <template v-else>
          <MTextField
            :model-value="materialQuery"
            leading-icon="search"
            placeholder="输入资料标题或课程名搜索站内已发布资料..."
            @update:model-value="onMaterialQueryInput"
          />
          <div v-if="materialSearching" class="flex justify-center py-2">
            <MLoadingIndicator :size="24" />
          </div>
          <ul
            v-else-if="materialCandidates.length > 0"
            class="max-h-44 space-y-1 overflow-y-auto pt-1"
          >
            <li
              v-for="mat in materialCandidates"
              :key="mat.id"
              class="flex cursor-pointer items-center justify-between gap-2 rounded-lg px-2.5 py-1.5 transition-colors hover:bg-surface-container"
              @click="selectedMaterial = mat; materialCandidates = []; materialQuery = ''"
            >
              <div class="min-w-0 flex-1">
                <p class="truncate typescale-body-sm font-medium text-on-surface">{{ mat.title }}</p>
                <p class="truncate typescale-label-sm text-on-surface-variant">
                  {{ mat.major_name }} · {{ mat.course_name }} · {{ mat.file_ext.toUpperCase() }}
                </p>
              </div>
              <MButton variant="text" size="xs" icon="add">选择</MButton>
            </li>
          </ul>
        </template>
      </div>

      <MBanner v-if="formError" tone="error">{{ formError }}</MBanner>

      <div class="flex justify-end gap-2">
        <MButton variant="text" :disabled="formSubmitting" @click="composerOpen = false">取消</MButton>
        <MButton
          variant="filled"
          icon="send"
          :loading="formSubmitting"
          :disabled="!content.trim()"
          @click="submitDynamic"
        >
          发布动态
        </MButton>
      </div>
    </MCard>

    <!-- 筛选与排序工具栏 -->
    <MCard variant="outlined" padding="sm" class="space-y-3">
      <div class="flex flex-col gap-2.5 sm:flex-row sm:items-center">
        <div class="min-w-0 flex-1">
          <MTextField
            :model-value="searchDraft"
            leading-icon="search"
            placeholder="搜索动态正文、课程或话题..."
            @update:model-value="onFeedSearchInput"
          />
        </div>
        <div class="w-full sm:w-52">
          <MSelect
            v-model="selectedMajorId"
            :options="majorFilterOptions"
            searchable
            search-placeholder="筛选专业..."
            aria-label="按专业筛选动态"
          />
        </div>
        <MSegmentedButton
          v-model="sortBy"
          :items="[
            { value: 'latest', label: '最新', icon: 'schedule' },
            { value: 'hot', label: '最热', icon: 'local_fire_department' },
          ]"
          density="compact"
          aria-label="动态排序方式"
        />
      </div>

      <div class="flex flex-wrap items-center gap-1.5">
        <MChip
          variant="filter"
          label="全部话题"
          :selected="!selectedTag"
          @update:selected="selectedTag = ''; page = 1; loadDynamics()"
        />
        <MChip
          v-for="tag in DYNAMIC_TAGS"
          :key="tag"
          variant="filter"
          :label="tag"
          :selected="selectedTag === tag"
          @update:selected="toggleTagFilter(tag)"
        />
      </div>
    </MCard>

    <!-- 列表主体 -->
    <MBanner v-if="loadError" tone="error" title="加载失败">
      {{ loadError }}
    </MBanner>

    <div v-else-if="loading && items.length === 0" class="flex flex-col items-center gap-3 py-16">
      <MLoadingIndicator contained :size="48" label="正在加载校园动态..." />
      <p class="typescale-body-sm text-on-surface-variant">正在加载校园动态...</p>
    </div>

    <MEmptyState
      v-else-if="displayItems.length === 0"
      icon="dynamic_feed"
      title="暂无校园动态"
      :description="keyword || selectedTag || selectedMajorId ? '没有找到符合当前筛选条件的动态' : '成为第一个分享经验或发布动态的同学吧！'"
    >
      <template #actions>
        <MButton variant="filled" icon="edit" @click="openComposer">
          发布第一条动态
        </MButton>
      </template>
    </MEmptyState>

    <div v-else class="space-y-3.5">
      <DynamicCard
        v-for="post in displayItems"
        :key="post.id"
        :post="post"
        :highlighted="highlightId === post.id"
        :default-expand-comments="highlightId === post.id"
        @updated="onDynamicUpdated"
        @deleted="deletingId = $event"
        @share="sharingPost = $event"
        @report="reportingPost = $event"
      />

      <div v-if="pageCount > 1" class="flex justify-center pt-2">
        <MPagination v-model:page="page" :page-count="pageCount" />
      </div>
    </div>

    <!-- 确认删除弹窗 -->
    <MDialog
      :open="deletingId !== null"
      size="sm"
      title="删除动态"
      icon="delete_outline"
      @update:open="!$event && (deletingId = null)"
    >
      <p class="typescale-body-md text-on-surface-variant">
        确定删除这条校园动态吗？删除后将不再对外展示。
      </p>
      <template #actions>
        <MButton variant="text" :disabled="deletingBusy" @click="deletingId = null">取消</MButton>
        <MButton variant="filled" tone="error" :loading="deletingBusy" @click="confirmDeleteDynamic">
          确认删除
        </MButton>
      </template>
    </MDialog>

    <ShareDialog
      :open="Boolean(sharingPost)"
      :title="sharingPost ? `@${sharingPost.user_nickname} 的校园动态` : ''"
      :subtitle="sharingPost?.course_name || sharingPost?.major_name || undefined"
      :url="shareUrl"
      :share-api-path="sharingPost ? `/api/dynamics/${sharingPost.id}/share` : ''"
      @update:open="!$event && (sharingPost = null)"
      @shared="sharingPost && onDynamicUpdated({ ...sharingPost, share_count: $event })"
    />

    <ReportDialog
      :dynamic="reportingPost"
      @close="reportingPost = null"
      @submitted="snackbar.show('举报已提交，管理员将尽快核查处理')"
    />
  </div>
</template>
