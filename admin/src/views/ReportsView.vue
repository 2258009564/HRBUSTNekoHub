<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { batchResolveReports, listReports, resolveReport, type ResolveAction } from '../api/admin'
import { usePagedList } from '../composables/usePagedList'
import {
  MButton,
  MDataTable,
  MDataTableToolbar,
  MDialog,
  MPagination,
  MSegmentedButton,
  MStatusPill,
  MTextarea,
  resolveReportStatus,
  useSnackbar,
  type MDataTableColumn,
} from '../m3'
import type { BatchResult, ReportItem } from '../types'
import { formatDateTime } from '../utils/format'

const snackbar = useSnackbar()

const list = usePagedList<ReportItem>(listReports, {
  onError: (error) => snackbar.error((error as Error).message || '加载举报列表失败'),
})

const selected = ref<(string | number)[]>([])
const confirm = ref<{ open: boolean; ids: number[]; action: ResolveAction; note: string; submitting: boolean }>({
  open: false,
  ids: [],
  action: 'dismiss',
  note: '',
  submitting: false,
})

const statusOptions = [
  { value: '', label: '全部' },
  { value: 'pending', label: '待处理' },
  { value: 'resolved_deleted', label: '已删资料' },
  { value: 'dismissed', label: '已驳回' },
]

const columns: MDataTableColumn[] = [
  { key: 'status', label: '状态', sortable: true, width: '128px' },
  { key: 'material_title', label: '被举报资料' },
  { key: 'uploader_name', label: '上传者' },
  { key: 'reason_type', label: '举报原因' },
  { key: 'reporter_name', label: '举报人' },
  { key: 'created_at', label: '举报时间', sortable: true, width: '168px' },
]

const REASON_LABELS: Record<string, string> = {
  mismatch: '内容与标题/专业不符',
  copyright: '侵权或未经授权转载',
  spam: '广告、引流或垃圾文件',
  illegal: '违法违规或不良内容',
  other: '其他问题',
}

function askResolve(ids: number[], action: ResolveAction) {
  confirm.value = { open: true, ids, action, note: '', submitting: false }
}

function reportBatch(result: BatchResult) {
  if (result.failed.length === 0) {
    snackbar.show(`已处理 ${result.succeeded.length} 项`)
    return
  }
  snackbar.error(
    `成功 ${result.succeeded.length} 项，失败 ${result.failed.length} 项：${result.failed
      .map((item) => `#${item.id} ${item.error}`)
      .join('；')}`,
    { duration: 9000 },
  )
}

async function submitResolve() {
  confirm.value.submitting = true
  try {
    if (confirm.value.ids.length === 1) {
      const res = await resolveReport(confirm.value.ids[0]!, confirm.value.action, confirm.value.note)
      snackbar.show(res.message)
    } else {
      reportBatch(
        await batchResolveReports(confirm.value.ids, confirm.value.action, confirm.value.note),
      )
    }
    confirm.value.open = false
    selected.value = []
    await list.refresh()
  } catch (error) {
    snackbar.error((error as Error).message || '处理失败')
  } finally {
    confirm.value.submitting = false
  }
}

onMounted(() => list.load())
</script>

<template>
  <div class="space-y-4">
    <MDataTableToolbar title="举报审核" :count="list.total.value" :selected-count="selected.length">
      <template #filters>
        <MSegmentedButton
          :model-value="list.status.value"
          :items="statusOptions"
          density="compact"
          aria-label="举报状态筛选"
          @update:model-value="list.setStatus(String($event))"
        />
      </template>

      <template #selection-actions>
        <MButton
          variant="tonal"
          size="s"
          icon="delete"
          @click="askResolve(selected.map(Number), 'delete_material')"
        >
          批量删除资料
        </MButton>
        <MButton
          variant="tonal"
          size="s"
          icon="check"
          @click="askResolve(selected.map(Number), 'dismiss')"
        >
          批量驳回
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
      empty-title="暂无举报记录"
      empty-description="所有举报都已处理完毕"
      aria-label="举报列表"
      @sort="list.setSort($event.key, $event.order)"
    >
      <template #cell-status="{ row }">
        <MStatusPill :meta="resolveReportStatus(row.status)" />
      </template>

      <template #cell-material_title="{ row }">
        <div class="font-medium text-on-surface">{{ row.material_title || `资料 #${row.material_id}` }}</div>
        <div class="typescale-body-sm text-on-surface-variant">
          {{ row.material_major }} · {{ row.material_course }}
        </div>
      </template>

      <template #cell-uploader_name="{ row }">
        <div class="flex flex-wrap items-center gap-2">
          <span>{{ row.uploader_name }}</span>
          <MStatusPill :badge="row.uploader_badge_kind" :label="row.uploader_badge" />
        </div>
      </template>

      <template #cell-reason_type="{ row }">
        <div>{{ REASON_LABELS[row.reason_type] ?? row.reason_type }}</div>
        <p v-if="row.detail" class="mt-1 rounded-xs bg-surface-container-high px-2 py-1 typescale-body-sm text-on-surface-variant">
          {{ row.detail }}
        </p>
      </template>

      <template #cell-reporter_name="{ row }">
        <div>{{ row.reporter_name }}</div>
        <div class="typescale-body-sm text-on-surface-variant">{{ row.reporter_email }}</div>
      </template>

      <template #cell-created_at="{ row }">
        {{ formatDateTime(row.created_at) }}
      </template>

      <template #row-actions="{ row }">
        <div v-if="row.status === 'pending'" class="flex justify-end gap-1">
          <MButton
            variant="text"
            size="s"
            tone="error"
            icon="delete"
            @click="askResolve([row.id], 'delete_material')"
          >
            删除资料
          </MButton>
          <MButton variant="text" size="s" icon="check" @click="askResolve([row.id], 'dismiss')">
            驳回
          </MButton>
        </div>
        <span v-else class="typescale-body-sm text-on-surface-variant">
          {{ row.admin_note || '已处理' }}
        </span>
      </template>
    </MDataTable>

    <MPagination
      v-if="list.pageCount.value > 1"
      :page="list.page.value"
      :page-count="list.pageCount.value"
      @update:page="list.setPage($event)"
    />

    <MDialog
      v-model:open="confirm.open"
      :title="confirm.action === 'delete_material' ? '确认删除被举报资料' : '确认驳回举报'"
      :icon="confirm.action === 'delete_material' ? 'delete' : 'check'"
    >
      <div class="space-y-4">
        <p>
          将对
          <strong>{{ confirm.ids.length }}</strong>
          条举报执行「{{ confirm.action === 'delete_material' ? '删除资料' : '驳回举报' }}」，
          {{ confirm.action === 'delete_material' ? '资料文件会同步从存储桶清理，且不可恢复。' : '举报记录会标记为已驳回。' }}
        </p>
        <MTextarea
          v-model="confirm.note"
          label="处理备注（可选）"
          :rows="2"
          placeholder="会记录在举报的处理备注里"
        />
      </div>

      <template #actions>
        <MButton variant="text" @click="confirm.open = false">取消</MButton>
        <MButton
          variant="filled"
          :tone="confirm.action === 'delete_material' ? 'error' : 'primary'"
          :loading="confirm.submitting"
          @click="submitResolve"
        >
          确认执行
        </MButton>
      </template>
    </MDialog>
  </div>
</template>
