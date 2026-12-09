<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  approveHiddenComment,
  batchResolveReports,
  deleteComment,
  listHiddenComments,
  listReports,
  resolveReport,
  resolveReportAppeal,
  type ResolveAction,
} from '../api/admin'
import { usePagedList } from '../composables/usePagedList'
import {
  MButton,
  MDataTable,
  MDataTableToolbar,
  MDialog,
  MPagination,
  MSegmentedButton,
  MStatusPill,
  MTag,
  MTextarea,
  resolveReportStatus,
  useSnackbar,
  type MDataTableColumn,
} from '../m3'
import type { BatchResult, HiddenCommentItem, ReportItem } from '../types'
import { formatDateTime } from '../utils/format'

const snackbar = useSnackbar()

const viewMode = ref<'reports' | 'hidden_comments'>('reports')
const viewModeOptions = [
  { value: 'reports', label: '举报审核' },
  { value: 'hidden_comments', label: '自动隐藏评论' },
]

const targetFilter = ref<'' | 'material' | 'comment' | 'dynamic'>('')
const appealFilter = ref<'' | 'has_appeal' | 'pending'>('')

const list = usePagedList<ReportItem>(listReports, {
  extraParams: () => ({
    target_type: targetFilter.value,
    appeal_status: appealFilter.value,
  }),
  onError: (error) => snackbar.error((error as Error).message || '加载举报列表失败'),
})

const hiddenList = usePagedList<HiddenCommentItem>(listHiddenComments, {
  onError: (error) => snackbar.error((error as Error).message || '加载自动隐藏评论失败'),
})

const hiddenColumns: MDataTableColumn[] = [
  { key: 'content', label: '隐藏评论内容' },
  { key: 'user_nickname', label: '评论作者', width: '180px' },
  { key: 'moderation_source', label: '隐藏原因', width: '240px' },
  { key: 'auto_hidden_at', label: '隐藏时间', sortable: true, width: '168px' },
]

const MODERATION_SOURCE_LABELS: Record<string, string> = {
  report_threshold: '多人举报触发',
  report_ai: '举报 AI 判定违规',
  auto_api: 'AI 自动审核',
}

const AI_REVIEW_META: Record<string, { label: string; tone: 'error' | 'success' | 'warning' }> = {
  violation: { label: 'AI 建议违规', tone: 'error' },
  safe: { label: 'AI 未见违规', tone: 'success' },
  uncertain: { label: 'AI 无法判定', tone: 'warning' },
}

function switchViewMode(next: 'reports' | 'hidden_comments') {
  viewMode.value = next
  if (next === 'hidden_comments') {
    hiddenList.load()
  } else {
    list.load()
  }
}

async function handleApproveHidden(row: HiddenCommentItem) {
  try {
    const res = await approveHiddenComment(row.id)
    snackbar.show(res.message)
    await hiddenList.refresh()
  } catch (error) {
    snackbar.error((error as Error).message || '放行失败')
  }
}

async function handleDeleteHidden(row: HiddenCommentItem) {
  try {
    const res = await deleteComment(row.id)
    snackbar.show(res.message)
    await hiddenList.refresh()
  } catch (error) {
    snackbar.error((error as Error).message || '删除失败')
  }
}

const selected = ref<(string | number)[]>([])
const confirm = ref<{
  open: boolean
  ids: number[]
  action: ResolveAction
  note: string
  submitting: boolean
  previewRow?: ReportItem | null
}>({
  open: false,
  ids: [],
  action: 'dismiss',
  note: '',
  submitting: false,
  previewRow: null,
})

const appealConfirm = ref<{
  open: boolean
  row: ReportItem | null
  action: 'approve' | 'reject'
  note: string
  submitting: boolean
}>({
  open: false,
  row: null,
  action: 'approve',
  note: '',
  submitting: false,
})

const targetOptions = [
  { value: '', label: '全部类型' },
  { value: 'material', label: '资料举报' },
  { value: 'comment', label: '评论举报' },
  { value: 'dynamic', label: '动态举报' },
]

const appealOptions = [
  { value: '', label: '全部申诉状态' },
  { value: 'has_appeal', label: '有申诉' },
  { value: 'pending', label: '待审申诉' },
]

const APPEAL_STATUS_META: Record<string, { label: string; tone: 'warning' | 'success' | 'error' }> = {
  pending: { label: '待审申诉', tone: 'warning' },
  approved: { label: '申诉通过', tone: 'success' },
  rejected: { label: '申诉驳回', tone: 'error' },
}

const statusOptions = [
  { value: '', label: '全部' },
  { value: 'pending', label: '待处理' },
  { value: 'resolved_hidden', label: '已隐藏' },
  { value: 'resolved_deleted', label: '已删内容' },
  { value: 'dismissed', label: '已驳回' },
]

const columns: MDataTableColumn[] = [
  { key: 'status', label: '状态 / 类型', sortable: true, width: '164px' },
  { key: 'material_title', label: '被举报内容' },
  { key: 'uploader_name', label: '被举报人' },
  { key: 'reason_type', label: '举报原因' },
  { key: 'reporter_name', label: '举报人' },
  { key: 'created_at', label: '举报时间', sortable: true, width: '168px' },
]

const REASON_LABELS: Record<string, string> = {
  mismatch: '内容与标题/专业不符',
  copyright: '侵权或未经授权转载',
  abuse: '人身攻击、辱骂或不友善言论',
  misleading: '误导信息或虚假内容',
  spam: '广告、引流或垃圾/刷屏内容',
  illegal: '违法违规或不良内容',
  other: '其他问题',
}

function setTargetFilter(next: '' | 'material' | 'comment' | 'dynamic') {
  targetFilter.value = next
  selected.value = []
  list.setPage(1)
}

function setAppealFilter(next: '' | 'has_appeal' | 'pending') {
  appealFilter.value = next
  selected.value = []
  list.setPage(1)
}

function confirmTitle(action: ResolveAction): string {
  switch (action) {
    case 'delete_material':
      return '确认删除被举报资料'
    case 'delete_comment':
      return '确认删除被举报评论'
    case 'delete_target':
      return '确认清理违规内容'
    case 'hide_target':
      return '确认临时隐藏被举报内容'
    default:
      return '确认驳回举报'
  }
}

function confirmDescription(action: ResolveAction): string {
  switch (action) {
    case 'delete_material':
      return '执行「删除资料」后，资料文件将从存储桶清理，且不可恢复。'
    case 'delete_comment':
      return '执行「删除评论」后，该评论（及主评下回复）将被移除且相关举报同步关闭。'
    case 'delete_target':
      return '执行「清理违规内容」后，将按举报类型自动删除对应的违规资料、评论或动态。'
    case 'hide_target':
      return '执行「临时隐藏」后，目标内容将暂不对公众展示，作者可在申诉或后台复核后恢复。'
    default:
      return '举报记录会标记为已驳回，目标内容保留不受影响。'
  }
}

function askResolve(ids: number[], action: ResolveAction, previewRow: ReportItem | null = null) {
  confirm.value = { open: true, ids, action, note: '', submitting: false, previewRow }
}

function askResolveAppeal(row: ReportItem, action: 'approve' | 'reject') {
  appealConfirm.value = { open: true, row, action, note: '', submitting: false }
}

async function submitAppealResolve() {
  if (!appealConfirm.value.row) return
  appealConfirm.value.submitting = true
  try {
    const res = await resolveReportAppeal(
      appealConfirm.value.row.id,
      appealConfirm.value.action,
      appealConfirm.value.note,
    )
    snackbar.show(res.message)
    appealConfirm.value.open = false
    await list.refresh()
  } catch (error) {
    snackbar.error((error as Error).message || '处理申诉失败')
  } finally {
    appealConfirm.value.submitting = false
  }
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
    <div class="flex flex-wrap items-center justify-between gap-2">
      <MSegmentedButton
        :model-value="viewMode"
        :items="viewModeOptions"
        density="compact"
        aria-label="审核视图切换"
        @update:model-value="switchViewMode($event as 'reports' | 'hidden_comments')"
      />
    </div>

    <template v-if="viewMode === 'reports'">
    <MDataTableToolbar title="举报审核" :count="list.total.value" :selected-count="selected.length">
      <template #filters>
        <MSegmentedButton
          :model-value="targetFilter"
          :items="targetOptions"
          density="compact"
          aria-label="举报对象类型筛选"
          @update:model-value="setTargetFilter($event as '' | 'material' | 'comment' | 'dynamic')"
        />
        <MSegmentedButton
          :model-value="list.status.value"
          :items="statusOptions"
          density="compact"
          aria-label="举报状态筛选"
          @update:model-value="list.setStatus(String($event))"
        />
        <MSegmentedButton
          :model-value="appealFilter"
          :items="appealOptions"
          density="compact"
          aria-label="申诉状态筛选"
          @update:model-value="setAppealFilter($event as '' | 'has_appeal' | 'pending')"
        />
      </template>

      <template #selection-actions>
        <MButton
          variant="tonal"
          size="s"
          icon="visibility_off"
          @click="askResolve(selected.map(Number), 'hide_target')"
        >
          批量临时隐藏
        </MButton>
        <MButton
          variant="tonal"
          size="s"
          tone="error"
          icon="delete"
          @click="askResolve(selected.map(Number), 'delete_target')"
        >
          批量清理违规内容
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
        <div class="flex flex-wrap items-center gap-1.5">
          <MTag
            :label="row.target_type === 'comment' ? '评论' : row.target_type === 'dynamic' ? '动态' : '资料'"
            :tone="row.target_type === 'comment' ? 'tertiary' : row.target_type === 'dynamic' ? 'secondary' : 'primary'"
          />
          <MStatusPill :meta="resolveReportStatus(row.status)" />
          <MTag
            v-if="row.target_type === 'comment' && row.comment_status === 'hidden'"
            label="已自动隐藏"
            tone="warning"
          />
          <MTag
            v-if="row.target_type === 'comment' && row.comment_auto_hide_immune"
            label="免自动隐藏"
            tone="primary"
          />
          <MTag
            v-if="row.ai_review_status && AI_REVIEW_META[row.ai_review_status]"
            :label="AI_REVIEW_META[row.ai_review_status]!.label"
            :tone="AI_REVIEW_META[row.ai_review_status]!.tone"
          />
          <MTag
            v-if="row.appeal_status && APPEAL_STATUS_META[row.appeal_status]"
            :label="APPEAL_STATUS_META[row.appeal_status]!.label"
            :tone="APPEAL_STATUS_META[row.appeal_status]!.tone"
          />
        </div>
      </template>

      <template #cell-material_title="{ row }">
        <template v-if="row.target_type === 'comment'">
          <p class="line-clamp-2 rounded-xs bg-surface-container-high px-2.5 py-1.5 typescale-body-md text-on-surface">
            {{ row.comment_content || `评论 #${row.comment_id}` }}
          </p>
          <div class="mt-1 typescale-body-sm text-on-surface-variant">
            所属资料：{{ row.material_title || `#${row.material_id}` }} · {{ row.material_course }}
          </div>
          <div v-if="row.comment_moderation_reason" class="mt-1 typescale-body-sm text-warning">
            自动处理说明：{{ row.comment_moderation_reason }}
          </div>
        </template>
        <template v-else-if="row.target_type === 'dynamic'">
          <p class="line-clamp-2 rounded-xs bg-surface-container-high px-2.5 py-1.5 typescale-body-md text-on-surface">
            {{ row.dynamic_content || `动态 #${row.dynamic_id}` }}
          </p>
          <div class="mt-1 typescale-body-sm text-on-surface-variant">
            校园动态 #{{ row.dynamic_id }}
          </div>
        </template>
        <template v-else>
          <div class="font-medium text-on-surface">{{ row.material_title || `资料 #${row.material_id}` }}</div>
          <div class="typescale-body-sm text-on-surface-variant">
            {{ row.material_major }} · {{ row.material_course }}
          </div>
        </template>
      </template>

      <template #cell-uploader_name="{ row }">
        <div v-if="row.target_type === 'comment'" class="flex flex-wrap items-center gap-2">
          <span>{{ row.comment_author_name || '已注销用户' }}</span>
          <MStatusPill
            v-if="row.comment_author_name"
            :badge="row.comment_author_badge_kind"
            :label="row.comment_author_badge"
            :role="row.comment_author_role"
          />
        </div>
        <div v-else-if="row.target_type === 'dynamic'" class="flex flex-wrap items-center gap-2">
          <span>{{ row.dynamic_author_name || '已注销用户' }}</span>
          <MStatusPill
            v-if="row.dynamic_author_name"
            :badge="row.dynamic_author_badge_kind"
            :label="row.dynamic_author_badge"
            :role="row.dynamic_author_role"
          />
        </div>
        <div v-else class="flex flex-wrap items-center gap-2">
          <span>{{ row.uploader_name }}</span>
          <MStatusPill :badge="row.uploader_badge_kind" :label="row.uploader_badge" :role="row.uploader_role" />
        </div>
      </template>

      <template #cell-reason_type="{ row }">
        <div>{{ REASON_LABELS[row.reason_type] ?? row.reason_type }}</div>
        <p v-if="row.detail" class="mt-1 rounded-xs bg-surface-container-high px-2 py-1 typescale-body-sm text-on-surface-variant">
          {{ row.detail }}
        </p>
        <p
          v-if="row.ai_review_reason"
          class="mt-1 rounded-xs border border-outline-variant/60 bg-surface-container px-2 py-1 typescale-body-sm text-on-surface-variant"
        >
          AI 初审：{{ row.ai_review_reason }}
        </p>
        <div
          v-if="row.appeal_tag || row.appeal_detail"
          class="mt-1.5 space-y-1 rounded-lg border border-primary/40 bg-primary-container/25 px-2.5 py-2 typescale-body-sm"
        >
          <div class="flex flex-wrap items-center gap-1.5">
            <span class="font-medium text-primary">作者申诉</span>
            <MTag v-if="row.appeal_tag" :label="row.appeal_tag" tone="tertiary" />
          </div>
          <p v-if="row.appeal_detail" class="whitespace-pre-wrap break-words text-on-surface">
            {{ row.appeal_detail }}
          </p>
          <p v-if="row.appeal_note" class="text-on-surface-variant">
            复核回复：{{ row.appeal_note }}
          </p>
        </div>
      </template>

      <template #cell-reporter_name="{ row }">
        <div>{{ row.reporter_name }}</div>
        <div class="typescale-body-sm text-on-surface-variant">{{ row.reporter_email }}</div>
      </template>

      <template #cell-created_at="{ row }">
        {{ formatDateTime(row.created_at) }}
      </template>

      <template #row-actions="{ row }">
        <div v-if="row.status === 'pending'" class="flex flex-wrap justify-end gap-1">
          <MButton
            variant="text"
            size="s"
            icon="visibility_off"
            @click="askResolve([row.id], 'hide_target', row as ReportItem)"
          >
            临时隐藏
          </MButton>
          <MButton
            variant="text"
            size="s"
            tone="error"
            icon="delete"
            @click="
              askResolve(
                [row.id],
                row.target_type === 'comment'
                  ? 'delete_comment'
                  : row.target_type === 'dynamic'
                    ? 'delete_target'
                    : 'delete_material',
                row as ReportItem,
              )
            "
          >
            {{ row.target_type === 'comment' ? '删除评论' : row.target_type === 'dynamic' ? '删除动态' : '删除资料' }}
          </MButton>
          <MButton
            variant="text"
            size="s"
            icon="check"
            @click="askResolve([row.id], 'dismiss', row as ReportItem)"
          >
            {{ row.target_type === 'comment' && row.comment_status === 'hidden' ? '恢复显示并驳回' : '驳回' }}
          </MButton>
        </div>
        <div v-else-if="row.appeal_status === 'pending'" class="flex justify-end gap-1">
          <MButton
            variant="tonal"
            size="s"
            icon="check"
            @click="askResolveAppeal(row as ReportItem, 'approve')"
          >
            通过申诉
          </MButton>
          <MButton
            variant="text"
            size="s"
            tone="error"
            icon="close"
            @click="askResolveAppeal(row as ReportItem, 'reject')"
          >
            驳回申诉
          </MButton>
        </div>
        <span v-else class="typescale-body-sm text-on-surface-variant">
          {{ row.appeal_note || row.admin_note || '已处理' }}
        </span>
      </template>
    </MDataTable>

    <MPagination
      v-if="list.pageCount.value > 1"
      :page="list.page.value"
      :page-count="list.pageCount.value"
      @update:page="list.setPage($event)"
    />
    </template>

    <template v-else>
      <MDataTableToolbar title="自动隐藏待审评论" :count="hiddenList.total.value" />
      <MDataTable
        :rows="hiddenList.items.value"
        :columns="hiddenColumns"
        :loading="hiddenList.loading.value"
        :sort-by="hiddenList.sortBy.value"
        :sort-order="hiddenList.order.value"
        empty-title="暂无自动隐藏评论"
        empty-description="当前没有待人工复核的隐藏评论"
        aria-label="自动隐藏评论列表"
        @sort="hiddenList.setSort($event.key, $event.order)"
      >
        <template #cell-content="{ row }">
          <p class="line-clamp-3 rounded-xs bg-surface-container-high px-2.5 py-1.5 typescale-body-md text-on-surface">
            {{ row.content }}
          </p>
          <div class="mt-1 typescale-body-sm text-on-surface-variant">
            所属资料：{{ row.material_title || `#${row.material_id}` }}
          </div>
        </template>

        <template #cell-user_nickname="{ row }">
          <div class="flex flex-wrap items-center gap-2">
            <span>{{ row.user_nickname }}</span>
            <MStatusPill :badge="row.user_badge_kind" :label="row.user_badge" :role="row.user_role" />
          </div>
        </template>

        <template #cell-moderation_source="{ row }">
          <div class="space-y-1">
            <MTag
              :label="MODERATION_SOURCE_LABELS[row.moderation_source] ?? (row.moderation_source || '自动隐藏')"
              tone="warning"
            />
            <p v-if="row.moderation_reason" class="typescale-body-sm text-on-surface-variant">
              {{ row.moderation_reason }}
            </p>
          </div>
        </template>

        <template #cell-auto_hidden_at="{ row }">
          {{ formatDateTime(row.auto_hidden_at || row.created_at) }}
        </template>

        <template #row-actions="{ row }">
          <div class="flex justify-end gap-1">
            <MButton
              variant="tonal"
              size="s"
              icon="check"
              @click="handleApproveHidden(row as HiddenCommentItem)"
            >
              放行恢复
            </MButton>
            <MButton
              variant="text"
              size="s"
              tone="error"
              icon="delete"
              @click="handleDeleteHidden(row as HiddenCommentItem)"
            >
              确认删除
            </MButton>
          </div>
        </template>
      </MDataTable>

      <MPagination
        v-if="hiddenList.pageCount.value > 1"
        :page="hiddenList.page.value"
        :page-count="hiddenList.pageCount.value"
        @update:page="hiddenList.setPage($event)"
      />
    </template>

    <MDialog
      v-model:open="confirm.open"
      :title="confirmTitle(confirm.action)"
      :icon="confirm.action === 'dismiss' ? 'check' : confirm.action === 'hide_target' ? 'visibility_off' : 'delete'"
    >
      <div class="space-y-4">
        <p>
          将处理 <strong>{{ confirm.ids.length }}</strong> 条举报：{{ confirmDescription(confirm.action) }}
        </p>
        <div
          v-if="confirm.previewRow && (confirm.previewRow.appeal_tag || confirm.previewRow.appeal_detail)"
          class="space-y-1.5 rounded-xl border border-primary/40 bg-primary-container/25 p-3.5 typescale-body-sm"
        >
          <div class="flex flex-wrap items-center gap-1.5">
            <span class="font-medium text-primary">作者提交的申诉</span>
            <MTag v-if="confirm.previewRow.appeal_tag" :label="confirm.previewRow.appeal_tag" tone="tertiary" />
          </div>
          <p v-if="confirm.previewRow.appeal_detail" class="whitespace-pre-wrap break-words text-on-surface">
            {{ confirm.previewRow.appeal_detail }}
          </p>
        </div>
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
          :tone="confirm.action === 'dismiss' ? 'primary' : 'error'"
          :loading="confirm.submitting"
          @click="submitResolve"
        >
          确认执行
        </MButton>
      </template>
    </MDialog>

    <MDialog
      v-model:open="appealConfirm.open"
      :title="appealConfirm.action === 'approve' ? '确认通过申诉' : '确认驳回申诉'"
      :icon="appealConfirm.action === 'approve' ? 'check' : 'close'"
    >
      <div v-if="appealConfirm.row" class="space-y-4">
        <p class="typescale-body-md text-on-surface">
          <template v-if="appealConfirm.action === 'approve'">
            通过申诉后{{
              appealConfirm.row.status === 'resolved_hidden'
                ? '将自动恢复目标内容的公开显示'
                : appealConfirm.row.target_type === 'comment' && appealConfirm.row.status === 'resolved_deleted'
                  ? '将自动恢复被删评论的显示（若所属资料仍有效）'
                  : '将标记该申诉为已通过'
            }}。
          </template>
          <template v-else>
            驳回申诉后将维持原举报处理结果。
          </template>
        </p>
        <div class="space-y-1.5 rounded-xl border border-primary/40 bg-primary-container/25 p-3.5 typescale-body-sm">
          <div class="flex flex-wrap items-center gap-1.5">
            <span class="font-medium text-primary">作者申诉内容</span>
            <MTag v-if="appealConfirm.row.appeal_tag" :label="appealConfirm.row.appeal_tag" tone="tertiary" />
          </div>
          <p class="whitespace-pre-wrap break-words text-on-surface">
            {{ appealConfirm.row.appeal_detail }}
          </p>
        </div>
        <MTextarea
          v-model="appealConfirm.note"
          label="复核备注（可选）"
          :rows="2"
          placeholder="会同步显示给申诉作者"
        />
      </div>

      <template #actions>
        <MButton variant="text" @click="appealConfirm.open = false">取消</MButton>
        <MButton
          variant="filled"
          :tone="appealConfirm.action === 'approve' ? 'primary' : 'error'"
          :loading="appealConfirm.submitting"
          @click="submitAppealResolve"
        >
          确认提交
        </MButton>
      </template>
    </MDialog>
  </div>
</template>
