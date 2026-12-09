<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  batchDeleteMaterials,
  batchSetMaterialsOutdated,
  deleteMaterial,
  hideContent,
  listMaterials,
  restoreContent,
  setMaterialFeatured,
  setMaterialOutdated,
} from '../api/admin'
import { usePagedList } from '../composables/usePagedList'
import {
  MBanner,
  MButton,
  MDataTable,
  MDataTableToolbar,
  MDialog,
  MPagination,
  MSearchBar,
  MSegmentedButton,
  MStatusPill,
  MTag,
  MTextarea,
  resolveMaterialStatus,
  useDebouncedFn,
  useSnackbar,
  type MDataTableColumn,
} from '../m3'
import type { BatchResult, Material } from '../types'
import { formatBytes, formatDateTime, gradeLabel } from '../utils/format'

const snackbar = useSnackbar()

const outdatedFilter = ref<'' | 'only' | 'has_feedback' | 'exclude'>('')

const list = usePagedList<Material>(listMaterials, {
  extraParams: () => ({ outdated: outdatedFilter.value }),
  onError: (error) => snackbar.error((error as Error).message || '加载资料列表失败'),
})

const search = ref('')
const selected = ref<(string | number)[]>([])
const confirm = ref<{ open: boolean; ids: number[]; submitting: boolean }>({
  open: false,
  ids: [],
  submitting: false,
})

const outdatedDialog = ref<{
  open: boolean
  ids: number[]
  isOutdated: boolean
  reason: string
  submitting: boolean
}>({
  open: false,
  ids: [],
  isOutdated: true,
  reason: '',
  submitting: false,
})

const hideDialog = ref<{
  open: boolean
  row: Material | null
  reason: string
  submitting: boolean
}>({
  open: false,
  row: null,
  reason: '',
  submitting: false,
})

const restoringId = ref<number | null>(null)

function setOutdatedFilter(next: '' | 'only' | 'has_feedback' | 'exclude') {
  outdatedFilter.value = next
  selected.value = []
  list.setPage(1)
}

function openOutdatedDialog(ids: number[], isOutdated: boolean, initialReason = '') {
  outdatedDialog.value = {
    open: true,
    ids,
    isOutdated,
    reason: initialReason,
    submitting: false,
  }
}

async function submitOutdatedDialog() {
  if (outdatedDialog.value.ids.length === 0 || outdatedDialog.value.submitting) return
  outdatedDialog.value.submitting = true
  try {
    if (outdatedDialog.value.ids.length === 1) {
      const res = await setMaterialOutdated(
        outdatedDialog.value.ids[0]!,
        outdatedDialog.value.isOutdated,
        outdatedDialog.value.reason.trim(),
      )
      snackbar.show(res.message)
    } else {
      const res = await batchSetMaterialsOutdated(
        outdatedDialog.value.ids,
        outdatedDialog.value.isOutdated,
        outdatedDialog.value.reason.trim(),
      )
      snackbar.show(`已处理 ${res.succeeded.length} 份资料`)
    }
    outdatedDialog.value.open = false
    selected.value = []
    await list.refresh()
  } catch (e) {
    snackbar.error((e as Error).message || '更新资料过时状态失败')
  } finally {
    outdatedDialog.value.submitting = false
  }
}

function openHideDialog(row: Material) {
  hideDialog.value = {
    open: true,
    row,
    reason: '',
    submitting: false,
  }
}

async function submitHideDialog() {
  if (!hideDialog.value.row || hideDialog.value.submitting) return
  hideDialog.value.submitting = true
  try {
    const res = await hideContent(
      'material',
      hideDialog.value.row.id,
      hideDialog.value.reason.trim() || '管理员临时隐藏处理',
    )
    snackbar.show(res.message)
    hideDialog.value.open = false
    await list.refresh()
  } catch (e) {
    snackbar.error((e as Error).message || '临时隐藏失败')
  } finally {
    hideDialog.value.submitting = false
  }
}

async function handleRestoreMaterial(row: Material) {
  if (restoringId.value === row.id) return
  restoringId.value = row.id
  try {
    const res = await restoreContent('material', row.id, '管理员审核恢复资料可见')
    snackbar.show(res.message)
    await list.refresh()
  } catch (e) {
    snackbar.error((e as Error).message || '恢复资料失败')
  } finally {
    restoringId.value = null
  }
}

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
  { value: 'hidden', label: '已隐藏' },
  { value: 'pending', label: '待确认' },
  { value: 'deleted', label: '已删除' },
]

const outdatedOptions = [
  { value: '', label: '全部时效' },
  { value: 'only', label: '仅看已过时' },
  { value: 'has_feedback', label: '有用户反馈' },
  { value: 'exclude', label: '仅正常未过时' },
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
        <MSegmentedButton
          :model-value="outdatedFilter"
          :items="outdatedOptions"
          density="compact"
          aria-label="资料时效筛选"
          @update:model-value="setOutdatedFilter($event as '' | 'only' | 'has_feedback' | 'exclude')"
        />
      </template>

      <template #selection-actions>
        <MButton
          variant="tonal"
          size="s"
          icon="history"
          @click="openOutdatedDialog(selected.map(Number), true)"
        >
          批量标记过时
        </MButton>
        <MButton
          variant="tonal"
          size="s"
          icon="check"
          @click="openOutdatedDialog(selected.map(Number), false)"
        >
          批量取消过时
        </MButton>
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
          <MTag v-if="row.is_outdated" label="已过时" tone="warning" icon="history" />
          <MTag
            v-if="row.outdated_feedback_count"
            :label="`${row.outdated_feedback_count} 条反馈待核实`"
            tone="warning"
          />
          <span class="font-medium text-on-surface">{{ row.title }}</span>
        </div>
        <div class="typescale-body-sm text-on-surface-variant">
          <template v-if="row.category === 'major'">专业资料 · {{ row.file_name }}</template>
          <template v-else>{{ row.course_name }} · {{ row.file_name }}</template>
        </div>
        <div v-if="row.is_outdated && row.outdated_reason" class="mt-0.5 typescale-body-sm text-warning">
          过时说明：{{ row.outdated_reason }}
        </div>
        <div v-if="row.status === 'hidden' && row.hidden_reason" class="mt-0.5 typescale-body-sm text-error">
          隐藏原因：{{ row.hidden_reason }}
        </div>
      </template>

      <template #cell-major_name="{ row }">
        <span v-if="row.category === 'major'" class="text-on-surface-variant">专业资料（专业专题）</span>
        <template v-else>{{ row.major_name }} · {{ gradeLabel(row.grade) }}</template>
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
        <div v-if="row.status !== 'deleted'" class="flex flex-wrap justify-end gap-1">
          <MButton
            v-if="row.status === 'hidden'"
            variant="tonal"
            size="s"
            icon="restore"
            :loading="restoringId === row.id"
            @click="handleRestoreMaterial(row as Material)"
          >
            恢复可见
          </MButton>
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
            v-if="row.status === 'active' || row.status === 'hidden'"
            variant="text"
            size="s"
            icon="history"
            @click="openOutdatedDialog([row.id], !row.is_outdated, row.outdated_reason || '')"
          >
            {{ row.is_outdated ? '取消过时' : '标记过时' }}
          </MButton>
          <MButton
            v-if="row.status === 'active'"
            variant="text"
            size="s"
            icon="visibility_off"
            @click="openHideDialog(row as Material)"
          >
            临时隐藏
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

    <MDialog v-model:open="outdatedDialog.open" :title="outdatedDialog.isOutdated ? '标记资料为已过时' : '取消资料过时标记'" icon="history">
      <div class="space-y-4">
        <p class="typescale-body-md text-on-surface">
          将对选中的 <strong>{{ outdatedDialog.ids.length }}</strong> 份资料
          {{ outdatedDialog.isOutdated ? '添加「已过时」提醒标签（仍保留预览与下载）' : '取消「已过时」标记' }}。
        </p>
        <MTextarea
          v-if="outdatedDialog.isOutdated"
          v-model="outdatedDialog.reason"
          label="过时说明（可选，展示在资料卡片与详情中）"
          :rows="3"
          :maxlength="300"
          placeholder="例如：教材已换版，部分章节题型调整..."
        />
      </div>
      <template #actions>
        <MButton variant="text" @click="outdatedDialog.open = false">取消</MButton>
        <MButton variant="filled" :loading="outdatedDialog.submitting" @click="submitOutdatedDialog">
          确认保存
        </MButton>
      </template>
    </MDialog>

    <MDialog v-model:open="hideDialog.open" title="临时隐藏学习资料" icon="visibility_off">
      <div v-if="hideDialog.row" class="space-y-4">
        <MBanner tone="warning">
          临时隐藏后资料不会删除 R2 存储文件，上传者在「我的上传」可见提示，其他用户不可浏览或下载；可在「审核与隐藏」工作台随时恢复。
        </MBanner>
        <p class="typescale-body-md text-on-surface">
          目标资料：<strong>{{ hideDialog.row.title }}</strong>
        </p>
        <MTextarea
          v-model="hideDialog.reason"
          label="隐藏原因（必填或留空使用默认说明）"
          :rows="3"
          :maxlength="255"
          placeholder="说明临时隐藏核查的原因..."
        />
      </div>
      <template #actions>
        <MButton variant="text" @click="hideDialog.open = false">取消</MButton>
        <MButton variant="filled" :loading="hideDialog.submitting" @click="submitHideDialog">
          确认临时隐藏
        </MButton>
      </template>
    </MDialog>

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
