<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  batchSetMaterialsFeatured,
  listMaterials,
  setMaterialFeatured,
} from '../api/admin'
import { usePagedList } from '../composables/usePagedList'
import {
  MButton,
  MDataTable,
  MDataTableToolbar,
  MPagination,
  MSearchBar,
  MSegmentedButton,
  MStatusPill,
  MTag,
  useDebouncedFn,
  useSnackbar,
  type MDataTableColumn,
} from '../m3'
import type { BatchResult, Material } from '../types'
import { formatDateTime, gradeLabel } from '../utils/format'

const snackbar = useSnackbar()

type ViewTab = 'candidates' | 'featured' | 'all'
const viewTab = ref<ViewTab>('candidates')
const sortMode = ref<string>('recommend')
const search = ref('')
const selected = ref<(string | number)[]>([])
const busyId = ref<number | null>(null)
const batchBusy = ref(false)

const featuredQueryParam = computed(() => {
  if (viewTab.value === 'candidates') return 'false'
  if (viewTab.value === 'featured') return 'true'
  return ''
})

const list = usePagedList<Material>(listMaterials, {
  initialStatus: 'active',
  initialSort: 'recommend',
  initialOrder: 'desc',
  extraParams: () => ({
    featured: featuredQueryParam.value,
  }),
  onError: (error) => snackbar.error((error as Error).message || '加载精选列表失败'),
})

const debouncedSearch = useDebouncedFn(() => list.setQuery(search.value), 300)

const tabOptions = [
  { value: 'candidates', label: '高热度候选' },
  { value: 'featured', label: '已精选' },
  { value: 'all', label: '全部已发布' },
]

const sortOptions = [
  { value: 'recommend', label: '综合推荐' },
  { value: 'like_count', label: '最多点赞' },
  { value: 'favorite_count', label: '最多收藏' },
  { value: 'download_count', label: '最多下载' },
  { value: 'created_at', label: '最新发布' },
]

const columns: MDataTableColumn[] = [
  { key: 'title', label: '资料标题 / 课程', sortable: true },
  { key: 'major_name', label: '专业 / 年级' },
  { key: 'like_count', label: '点赞', align: 'end', sortable: true, width: '92px' },
  { key: 'favorite_count', label: '收藏', align: 'end', sortable: true, width: '92px' },
  { key: 'download_count', label: '下载', align: 'end', sortable: true, width: '92px' },
  { key: 'featured_at', label: '精选 / 上传时间', sortable: true, width: '168px' },
]

function switchTab(next: ViewTab) {
  viewTab.value = next
  selected.value = []
  const nextSort = next === 'featured' ? 'featured_at' : 'recommend'
  sortMode.value = nextSort
  list.setSort(nextSort, 'desc')
}

function selectSortMode(next: string) {
  sortMode.value = next
  list.setSort(next, 'desc')
}

function handleTableSort(payload: { key: string; order: 'asc' | 'desc' }) {
  sortMode.value = payload.key
  list.setSort(payload.key, payload.order)
}

async function toggleOne(row: Material, isFeatured: boolean) {
  busyId.value = row.id
  try {
    const res = await setMaterialFeatured(row.id, isFeatured)
    snackbar.show(res.message)
    selected.value = selected.value.filter((id) => Number(id) !== row.id)
    await list.refresh()
  } catch (error) {
    snackbar.error((error as Error).message || '操作失败')
  } finally {
    busyId.value = null
  }
}

function reportBatch(result: BatchResult, isFeatured: boolean) {
  const actionLabel = isFeatured ? '设为精选' : '取消精选'
  if (result.failed.length === 0) {
    snackbar.show(`已批量${actionLabel} ${result.succeeded.length} 份资料`)
    return
  }
  snackbar.error(
    `成功 ${result.succeeded.length} 项，失败 ${result.failed.length} 项：${result.failed
      .map((item) => `#${item.id} ${item.error}`)
      .join('；')}`,
    { duration: 9000 },
  )
}

async function submitBatch(isFeatured: boolean) {
  if (selected.value.length === 0) return
  batchBusy.value = true
  try {
    const res = await batchSetMaterialsFeatured(selected.value.map(Number), isFeatured)
    reportBatch(res, isFeatured)
    selected.value = []
    await list.refresh()
  } catch (error) {
    snackbar.error((error as Error).message || '批量操作失败')
  } finally {
    batchBusy.value = false
  }
}

onMounted(() => list.load())
</script>

<template>
  <div class="space-y-4">
    <MDataTableToolbar
      title="精选管理"
      :count="list.total.value"
      :selected-count="selected.length"
    >
      <template #filters>
        <MSegmentedButton
          :model-value="viewTab"
          :items="tabOptions"
          density="compact"
          aria-label="精选筛选视图"
          @update:model-value="switchTab($event as ViewTab)"
        />
        <MSearchBar
          v-model="search"
          class="h-10 w-full sm:w-72"
          placeholder="搜索标题、课程或文件名..."
          @update:model-value="debouncedSearch.run()"
          @submit="list.setQuery($event)"
        />
        <MSegmentedButton
          :model-value="sortMode"
          :items="sortOptions"
          density="compact"
          aria-label="精选排序优先级"
          @update:model-value="selectSortMode(String($event))"
        />
      </template>

      <template #selection-actions>
        <MButton
          v-if="viewTab !== 'featured'"
          variant="filled"
          size="s"
          icon="workspace_premium"
          :loading="batchBusy"
          @click="submitBatch(true)"
        >
          批量设为精选
        </MButton>
        <MButton
          v-if="viewTab !== 'candidates'"
          variant="tonal"
          size="s"
          icon="close"
          :loading="batchBusy"
          @click="submitBatch(false)"
        >
          批量取消精选
        </MButton>
      </template>
    </MDataTableToolbar>

    <MDataTable
      v-model:selected="selected"
      :rows="list.items.value"
      :columns="columns"
      :loading="list.loading.value"
      :sort-by="list.sortBy.value"
      :sort-order="list.order.value"
      selectable
      :empty-title="viewTab === 'featured' ? '暂未精选任何资料' : '暂无候选资料'"
      :empty-description="
        viewTab === 'featured'
          ? '可在「高热度候选」中优先挑选高赞、高收藏、高下载资料设为精选'
          : '换个搜索词或切换视图看看'
      "
      aria-label="精选资料列表"
      @sort="handleTableSort"
    >
      <template #cell-title="{ row }">
        <div class="flex flex-wrap items-center gap-1.5">
          <MTag v-if="row.is_featured" label="精选" tone="warning" icon="workspace_premium" />
          <MTag :label="(row.file_ext || 'file').toUpperCase()" tone="primary" />
          <span class="font-medium text-on-surface">{{ row.title }}</span>
        </div>
        <div class="mt-0.5 flex flex-wrap items-center gap-1.5 typescale-body-sm text-on-surface-variant">
          <span>{{ row.course_name }} · 上传者：{{ row.uploader_nickname }}</span>
          <MStatusPill
            icon-only
            :badge="row.uploader_badge_kind"
            :label="row.uploader_badge"
            :role="row.uploader_role"
          />
        </div>
      </template>

      <template #cell-major_name="{ row }">
        {{ row.major_name }} · {{ gradeLabel(row.grade) }}
      </template>

      <template #cell-like_count="{ row }">
        <span class="font-medium tabular-nums text-on-surface">{{ row.like_count ?? 0 }}</span>
      </template>

      <template #cell-favorite_count="{ row }">
        <span class="font-medium tabular-nums text-on-surface">{{ row.favorite_count ?? 0 }}</span>
      </template>

      <template #cell-download_count="{ row }">
        <span class="font-medium tabular-nums text-on-surface">{{ row.download_count }}</span>
      </template>

      <template #cell-featured_at="{ row }">
        <div v-if="row.is_featured && row.featured_at" class="text-primary">
          精选：{{ formatDateTime(row.featured_at) }}
        </div>
        <div class="typescale-body-sm text-on-surface-variant">
          上传：{{ formatDateTime(row.created_at) }}
        </div>
      </template>

      <template #row-actions="{ row }">
        <div class="flex justify-end">
          <MButton
            v-if="row.is_featured"
            variant="tonal"
            size="s"
            icon="close"
            :loading="busyId === row.id"
            @click="toggleOne(row as Material, false)"
          >
            取消精选
          </MButton>
          <MButton
            v-else
            variant="filled"
            size="s"
            icon="workspace_premium"
            :loading="busyId === row.id"
            @click="toggleOne(row as Material, true)"
          >
            设为精选
          </MButton>
        </div>
      </template>
    </MDataTable>

    <MPagination
      v-if="list.pageCount.value > 1"
      :page="list.page.value"
      :page-count="list.pageCount.value"
      @update:page="list.setPage($event)"
    />
  </div>
</template>
