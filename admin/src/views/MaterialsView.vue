<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { batchDeleteMaterials, deleteMaterial, listMaterials, setMaterialFeatured } from '../api/admin'
import { usePagedList } from '../composables/usePagedList'
import {
  MButton,
  MDataTable,
  MDataTableToolbar,
  MDialog,
  MPagination,
  MSearchBar,
  MSegmentedButton,
  MStatusPill,
  MTag,
  resolveMaterialStatus,
  useDebouncedFn,
  useSnackbar,
  type MDataTableColumn,
} from '../m3'
import type { BatchResult, Material } from '../types'
import { formatBytes, formatDateTime, gradeLabel } from '../utils/format'

const snackbar = useSnackbar()

const list = usePagedList<Material>(listMaterials, {
  onError: (error) => snackbar.error((error as Error).message || '加载资料列表失败'),
})

const search = ref('')
const selected = ref<(string | number)[]>([])
const confirm = ref<{ open: boolean; ids: number[]; submitting: boolean }>({
  open: false,
  ids: [],
  submitting: false,
})

const debouncedSearch = useDebouncedFn(() => list.setQuery(search.value), 300)
const togglingFeatureId = ref<number | null>(null)

async function toggleFeatured(row: Material) {
  togglingFeatureId.value = row.id
  try {
    const next = !row.is_featured
    const res = await setMaterialFeatured(row.id, next)
    snackbar.show(res.message)
    await list.refresh()
  } catch (error) {
    snackbar.error((error as Error).message || '更新精选状态失败')
  } finally {
    togglingFeatureId.value = null
  }
}

const statusOptions = [
  { value: '', label: '全部' },
  { value: 'active', label: '已发布' },
  { value: 'pending', label: '待确认' },
  { value: 'deleted', label: '已删除' },
]

const columns: MDataTableColumn[] = [
  { key: 'title', label: '标题 / 课程', sortable: true },
  { key: 'major_name', label: '专业 / 年级' },
  { key: 'uploader_nickname', label: '上传者' },
  { key: 'bucket_id', label: '存储桶' },
  { key: 'file_size', label: '大小', align: 'end', sortable: true },
  { key: 'download_count', label: '下载', align: 'end', sortable: true },
  { key: 'status', label: '状态' },
  { key: 'created_at', label: '上传时间', sortable: true, width: '168px' },
]

function askDelete(ids: number[]) {
  confirm.value = { open: true, ids, submitting: false }
}

function reportBatch(result: BatchResult) {
  if (result.failed.length === 0) {
    snackbar.show(`已删除 ${result.succeeded.length} 份资料`)
    return
  }
  snackbar.error(
    `成功 ${result.succeeded.length} 项，失败 ${result.failed.length} 项：${result.failed
      .map((item) => `#${item.id} ${item.error}`)
      .join('；')}`,
    { duration: 9000 },
  )
}

async function submitDelete() {
  confirm.value.submitting = true
  try {
    if (confirm.value.ids.length === 1) {
      await deleteMaterial(confirm.value.ids[0]!)
      snackbar.show('资料已删除并同步清理存储桶文件')
    } else {
      reportBatch(await batchDeleteMaterials(confirm.value.ids))
    }
    confirm.value.open = false
    selected.value = []
    await list.refresh()
  } catch (error) {
    snackbar.error((error as Error).message || '删除失败')
  } finally {
    confirm.value.submitting = false
  }
}

onMounted(() => list.load())
</script>

<template>
  <div class="space-y-4">
    <MDataTableToolbar title="资料管理" :count="list.total.value" :selected-count="selected.length">
      <template #filters>
        <MSearchBar
          v-model="search"
          class="h-10 w-full sm:w-80"
          placeholder="搜索标题、课程或文件名..."
          @update:model-value="debouncedSearch.run()"
          @submit="list.setQuery($event)"
        />
        <MSegmentedButton
          :model-value="list.status.value"
          :items="statusOptions"
          density="compact"
          aria-label="资料状态筛选"
          @update:model-value="list.setStatus(String($event))"
        />
      </template>

      <template #selection-actions>
        <MButton
          variant="tonal"
          size="s"
          tone="error"
          icon="delete"
          @click="askDelete(selected.map(Number))"
        >
          批量删除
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
      empty-title="暂无资料"
      empty-description="换个搜索词或状态筛选试试"
      aria-label="资料列表"
      @sort="list.setSort($event.key, $event.order)"
    >
      <template #cell-title="{ row }">
        <div class="flex flex-wrap items-center gap-1.5">
          <MTag v-if="row.is_featured" label="精选" tone="warning" icon="workspace_premium" />
          <span class="font-medium text-on-surface">{{ row.title }}</span>
        </div>
        <div class="typescale-body-sm text-on-surface-variant">{{ row.course_name }} · {{ row.file_name }}</div>
      </template>

      <template #cell-major_name="{ row }">
        {{ row.major_name }} · {{ gradeLabel(row.grade) }}
      </template>

      <template #cell-uploader_nickname="{ row }">
        <div class="flex flex-wrap items-center gap-2">
          <span>{{ row.uploader_nickname }}</span>
          <MStatusPill :badge="row.uploader_badge_kind" :label="row.uploader_badge" :role="row.uploader_role" />
        </div>
      </template>

      <template #cell-bucket_id="{ row }">
        <span class="font-mono typescale-body-sm text-on-surface-variant">{{ row.bucket_id || '—' }}</span>
      </template>

      <template #cell-file_size="{ row }">{{ formatBytes(row.file_size) }}</template>

      <template #cell-download_count="{ row }">{{ row.download_count }}</template>

      <template #cell-status="{ row }">
        <MStatusPill :meta="resolveMaterialStatus(row.status)" />
      </template>

      <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>

      <template #row-actions="{ row }">
        <div v-if="row.status !== 'deleted'" class="flex justify-end gap-1">
          <MButton
            v-if="row.status === 'active'"
            variant="text"
            size="s"
            :icon="row.is_featured ? 'close' : 'workspace_premium'"
            :loading="togglingFeatureId === row.id"
            @click="toggleFeatured(row as Material)"
          >
            {{ row.is_featured ? '取消精选' : '精选' }}
          </MButton>
          <MButton
            variant="text"
            size="s"
            tone="error"
            icon="delete"
            @click="askDelete([row.id])"
          >
            删除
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

    <MDialog v-model:open="confirm.open" title="确认删除资料" icon="delete">
      <p>
        即将删除 <strong>{{ confirm.ids.length }}</strong> 份资料，文件会同步从存储桶清理，且不可恢复。
      </p>
      <template #actions>
        <MButton variant="text" @click="confirm.open = false">取消</MButton>
        <MButton variant="filled" tone="error" :loading="confirm.submitting" @click="submitDelete">
          确认删除
        </MButton>
      </template>
    </MDialog>
  </div>
</template>
