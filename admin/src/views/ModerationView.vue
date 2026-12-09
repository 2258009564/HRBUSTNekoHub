<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  batchRestoreContents,
  deleteHiddenContent,
  listHiddenContents,
  listModerationLogs,
  restoreContent,
} from '../api/admin'
import {
  MBanner,
  MButton,
  MCard,
  MCheckbox,
  MDataTable,
  MDataTableToolbar,
  MDialog,
  MEmptyState,
  MLoadingIndicator,
  MPagination,
  MSegmentedButton,
  MSelect,
  MStatusPill,
  MTag,
  MTextarea,
  MTextField,
  type MDataTableColumn,
  useDebouncedFn,
  useSnackbar,
} from '../m3'
import type { HiddenContentItem, ModerationLogItem, ModerationTargetType } from '../types'

const route = useRoute()
const router = useRouter()
const snackbar = useSnackbar()

type ViewTab = 'hidden' | 'logs'

const activeTab = ref<ViewTab>(route.query.tab === 'logs' ? 'logs' : 'hidden')

const TARGET_LABELS: Record<string, string> = {
  material: '学习资料',
  comment: '资料评论',
  dynamic: '校园动态',
  dynamic_comment: '动态评论',
  collection: '学习合集',
}

const TARGET_TONES: Record<string, 'primary' | 'tertiary' | 'secondary' | 'neutral'> = {
  material: 'primary',
  comment: 'tertiary',
  dynamic: 'secondary',
  dynamic_comment: 'neutral',
  collection: 'primary',
}

function targetLabel(t: unknown): string {
  return TARGET_LABELS[String(t)] || String(t)
}

function targetTone(t: unknown): 'primary' | 'tertiary' | 'secondary' | 'neutral' {
  return TARGET_TONES[String(t)] || 'neutral'
}

const ACTION_LABELS: Record<string, { label: string; tone: 'warning' | 'success' | 'error' | 'neutral' }> = {
  hide: { label: '临时隐藏', tone: 'warning' },
  restore: { label: '恢复可见', tone: 'success' },
  delete: { label: '永久删除', tone: 'error' },
  mark_outdated: { label: '标记过时', tone: 'warning' },
  unmark_outdated: { label: '取消过时', tone: 'neutral' },
}

/* ------------------------------------------------------------------ 隐藏队列 */
const hiddenItems = ref<HiddenContentItem[]>([])
const hiddenTotal = ref(0)
const hiddenPage = ref(1)
const hiddenPageSize = 20
const hiddenCounts = ref<Record<ModerationTargetType, number>>({
  material: 0,
  comment: 0,
  dynamic: 0,
  dynamic_comment: 0,
  collection: 0,
})
const hiddenTypeFilter = ref<'' | ModerationTargetType>(
  typeof route.query.type === 'string' && route.query.type in TARGET_LABELS
    ? (route.query.type as ModerationTargetType)
    : '',
)
const hiddenSourceFilter = ref<'' | 'auto_api' | 'admin_manual'>('')
const hiddenSearchDraft = ref('')
const hiddenKeyword = ref('')
const hiddenLoading = ref(true)
const hiddenError = ref('')
const selectedKeys = ref<string[]>([])

function itemKey(item: HiddenContentItem): string {
  return `${item.target_type}:${item.target_id}`
}

const hiddenTotalAll = computed(() =>
  Object.values(hiddenCounts.value).reduce((sum, n) => sum + (Number(n) || 0), 0),
)
const hiddenPageCount = computed(() => Math.max(1, Math.ceil(hiddenTotal.value / hiddenPageSize)))

async function loadHidden() {
  hiddenLoading.value = true
  hiddenError.value = ''
  try {
    const res = await listHiddenContents({
      target_type: hiddenTypeFilter.value,
      source: hiddenSourceFilter.value,
      q: hiddenKeyword.value,
      page: hiddenPage.value,
      pageSize: hiddenPageSize,
    })
    hiddenItems.value = res.items
    hiddenTotal.value = res.total
    hiddenCounts.value = res.counts
    selectedKeys.value = []
  } catch (e) {
    hiddenError.value = (e as Error).message || '加载隐藏内容队列失败'
  } finally {
    hiddenLoading.value = false
  }
}

const debouncedHiddenSearch = useDebouncedFn(() => {
  hiddenKeyword.value = hiddenSearchDraft.value
  hiddenPage.value = 1
  void loadHidden()
}, 280)

function onHiddenSearch(val: string) {
  hiddenSearchDraft.value = val
  debouncedHiddenSearch.run()
}

watch([hiddenTypeFilter, hiddenSourceFilter], () => {
  hiddenPage.value = 1
  void loadHidden()
})

watch(hiddenPage, () => {
  void loadHidden()
})

/* ------------------------------------------------------------------ 恢复 / 删除弹窗 */
const restoreTarget = ref<HiddenContentItem | null>(null)
const restoreNote = ref('')
const restoreGrantImmune = ref(true)
const restoreBusy = ref(false)

const batchRestoreOpen = ref(false)
const batchRestoreNote = ref('')
const batchRestoreBusy = ref(false)

const deleteTarget = ref<HiddenContentItem | null>(null)
const deleteNote = ref('')
const deleteBusy = ref(false)

function openRestore(item: HiddenContentItem) {
  restoreTarget.value = item
  restoreNote.value = '管理员审核后恢复正常可见'
  restoreGrantImmune.value = true
}

async function submitRestore() {
  if (!restoreTarget.value || restoreBusy.value) return
  restoreBusy.value = true
  try {
    const res = await restoreContent(
      restoreTarget.value.target_type,
      restoreTarget.value.target_id,
      restoreNote.value.trim(),
      restoreGrantImmune.value,
    )
    snackbar.show(res.message || '已恢复可见')
    restoreTarget.value = null
    await loadHidden()
    if (logsLoaded.value) void loadLogs()
  } catch (e) {
    snackbar.error((e as Error).message || '恢复内容失败')
  } finally {
    restoreBusy.value = false
  }
}

async function submitBatchRestore() {
  if (selectedKeys.value.length === 0 || batchRestoreBusy.value) return
  batchRestoreBusy.value = true
  try {
    const items = selectedKeys.value
      .map((key) => {
        const [t, id] = key.split(':')
        return { target_type: t as ModerationTargetType, target_id: Number(id) }
      })
      .filter((it) => Boolean(it.target_type && it.target_id))
    const res = await batchRestoreContents(items, batchRestoreNote.value.trim())
    snackbar.show(`已恢复 ${res.succeeded.length} 项内容${res.failed.length ? `，失败 ${res.failed.length} 项` : ''}`)
    batchRestoreOpen.value = false
    batchRestoreNote.value = ''
    await loadHidden()
    if (logsLoaded.value) void loadLogs()
  } catch (e) {
    snackbar.error((e as Error).message || '批量恢复失败')
  } finally {
    batchRestoreBusy.value = false
  }
}

function openDelete(item: HiddenContentItem) {
  deleteTarget.value = item
  deleteNote.value = ''
}

async function submitDelete() {
  if (!deleteTarget.value || deleteBusy.value) return
  deleteBusy.value = true
  try {
    const res = await deleteHiddenContent(
      deleteTarget.value.target_type,
      deleteTarget.value.target_id,
      deleteNote.value.trim(),
    )
    snackbar.show(res.message || '已永久删除')
    deleteTarget.value = null
    await loadHidden()
    if (logsLoaded.value) void loadLogs()
  } catch (e) {
    snackbar.error((e as Error).message || '永久删除失败')
  } finally {
    deleteBusy.value = false
  }
}

function toggleSelectAllHidden(checked: boolean) {
  selectedKeys.value = checked ? hiddenItems.value.map(itemKey) : []
}

function toggleSelectHidden(item: HiddenContentItem, checked: boolean) {
  const k = itemKey(item)
  if (checked) {
    if (!selectedKeys.value.includes(k)) selectedKeys.value = [...selectedKeys.value, k]
  } else {
    selectedKeys.value = selectedKeys.value.filter((x) => x !== k)
  }
}

/* ------------------------------------------------------------------ 审计日志 */
const logs = ref<ModerationLogItem[]>([])
const logsTotal = ref(0)
const logsPage = ref(1)
const logsPageSize = 20
const logsLoaded = ref(false)
const logsLoading = ref(false)
const logsError = ref('')
const logTypeFilter = ref('')
const logActionFilter = ref('')
const logSearchDraft = ref('')
const logKeyword = ref('')

const logsPageCount = computed(() => Math.max(1, Math.ceil(logsTotal.value / logsPageSize)))

const logColumns: MDataTableColumn[] = [
  { key: 'created_at', label: '时间' },
  { key: 'action', label: '操作' },
  { key: 'target_type', label: '内容对象' },
  { key: 'operator_name', label: '执行人 / 来源' },
  { key: 'reason', label: '说明 / 原因' },
]

async function loadLogs() {
  logsLoading.value = true
  logsError.value = ''
  try {
    const res = await listModerationLogs({
      target_type: logTypeFilter.value,
      action: logActionFilter.value,
      q: logKeyword.value,
      page: logsPage.value,
      pageSize: logsPageSize,
    })
    logs.value = res.items
    logsTotal.value = res.total
    logsLoaded.value = true
  } catch (e) {
    logsError.value = (e as Error).message || '加载审核日志失败'
  } finally {
    logsLoading.value = false
  }
}

const debouncedLogSearch = useDebouncedFn(() => {
  logKeyword.value = logSearchDraft.value
  logsPage.value = 1
  void loadLogs()
}, 280)

function onLogSearch(val: string) {
  logSearchDraft.value = val
  debouncedLogSearch.run()
}

watch([logTypeFilter, logActionFilter], () => {
  logsPage.value = 1
  void loadLogs()
})

watch(logsPage, () => {
  void loadLogs()
})

watch(
  activeTab,
  (tab) => {
    router.replace({ query: { ...route.query, tab } })
    if (tab === 'logs' && !logsLoaded.value) {
      void loadLogs()
    }
  },
)

function formatDateTime(iso?: string | null): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString('zh-CN', { hour12: false })
}

void loadHidden()
if (activeTab.value === 'logs') {
  void loadLogs()
}
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="typescale-headline-sm font-semibold text-on-surface">审核与临时隐藏工作台</h1>
        <p class="mt-0.5 typescale-body-sm text-on-surface-variant">
          集中处理被 AI 自动拦截或管理员手动临时隐藏的资料、评论、校园动态与合集，支持核查后恢复可见或永久删除
        </p>
      </div>

      <MSegmentedButton
        v-model="activeTab"
        :items="[
          { value: 'hidden', label: `临时隐藏 (${hiddenTotalAll})`, icon: 'visibility_off' },
          { value: 'logs', label: '操作审计日志', icon: 'history' },
        ]"
        density="compact"
      />
    </div>

    <!-- Tab 1: 临时隐藏内容 -->
    <template v-if="activeTab === 'hidden'">
      <MCard variant="outlined" padding="sm" class="space-y-3">
        <div class="flex flex-wrap items-center gap-2">
          <MButton
            :variant="hiddenTypeFilter === '' ? 'filled' : 'tonal'"
            size="xs"
            @click="hiddenTypeFilter = ''"
          >
            全部 ({{ hiddenTotalAll }})
          </MButton>
          <MButton
            v-for="tKey in (['material', 'comment', 'dynamic', 'dynamic_comment', 'collection'] as ModerationTargetType[])"
            :key="tKey"
            :variant="hiddenTypeFilter === tKey ? 'filled' : 'tonal'"
            size="xs"
            @click="hiddenTypeFilter = tKey"
          >
            {{ targetLabel(tKey) }} ({{ hiddenCounts[tKey] || 0 }})
          </MButton>
        </div>

        <div class="flex flex-col gap-2.5 sm:flex-row sm:items-center">
          <div class="min-w-0 flex-1">
            <MTextField
              :model-value="hiddenSearchDraft"
              leading-icon="search"
              placeholder="搜索标题、正文摘要、作者或隐藏原因..."
              @update:model-value="onHiddenSearch"
            />
          </div>
          <div class="w-full sm:w-44">
            <MSelect
              v-model="hiddenSourceFilter"
              :options="[
                { value: '', label: '全部来源' },
                { value: 'admin_manual', label: '管理员临时隐藏' },
                { value: 'auto_api', label: 'AI 自动拦截' },
              ]"
            />
          </div>
          <MButton variant="tonal" size="s" icon="refresh" :loading="hiddenLoading" @click="loadHidden">
            刷新
          </MButton>
        </div>
      </MCard>

      <div
        v-if="selectedKeys.length > 0"
        class="flex flex-wrap items-center justify-between gap-2 rounded-2xl border border-primary/40 bg-primary-container/25 px-4 py-2.5"
      >
        <span class="typescale-label-lg text-on-surface">
          已选择 {{ selectedKeys.length }} 项隐藏内容
        </span>
        <div class="flex items-center gap-2">
          <MButton
            variant="filled"
            size="xs"
            icon="restore"
            @click="batchRestoreOpen = true"
          >
            批量恢复为正常可见
          </MButton>
          <MButton variant="text" size="xs" @click="selectedKeys = []">取消选择</MButton>
        </div>
      </div>

      <MBanner v-if="hiddenError" tone="error">{{ hiddenError }}</MBanner>

      <div v-else-if="hiddenLoading && hiddenItems.length === 0" class="flex justify-center py-16">
        <MLoadingIndicator contained :size="44" label="加载隐藏队列..." />
      </div>

      <MEmptyState
        v-else-if="hiddenItems.length === 0"
        icon="verified"
        title="当前没有待核查的临时隐藏内容"
        description="所有被暂时隐藏的资料、评论、动态和合集都会统一出现在这里"
      />

      <MCard v-else variant="outlined" padding="none" class="overflow-hidden">
        <div class="flex items-center justify-between border-b border-outline-variant/50 px-4 py-2.5">
          <label class="flex cursor-pointer items-center gap-2 typescale-label-md text-on-surface-variant">
            <MCheckbox
              :model-value="selectedKeys.length === hiddenItems.length && hiddenItems.length > 0"
              @update:model-value="toggleSelectAllHidden($event)"
            />
            <span>全选当前页 ({{ hiddenItems.length }})</span>
          </label>
          <span class="typescale-label-sm text-on-surface-variant">
            共 {{ hiddenTotal }} 条
          </span>
        </div>

        <ul class="divide-y divide-outline-variant/40">
          <li
            v-for="item in hiddenItems"
            :key="itemKey(item)"
            class="flex flex-col gap-3 px-4 py-3.5 sm:flex-row sm:items-start sm:justify-between"
          >
            <div class="flex min-w-0 flex-1 items-start gap-3">
              <MCheckbox
                :model-value="selectedKeys.includes(itemKey(item))"
                @update:model-value="toggleSelectHidden(item, $event)"
              />
              <div class="min-w-0 flex-1 space-y-1.5">
                <div class="flex flex-wrap items-center gap-1.5">
                  <MTag :label="TARGET_LABELS[item.target_type]" :tone="TARGET_TONES[item.target_type]" />
                  <MTag
                    :label="item.source === 'auto_api' ? 'AI 自动拦截' : '管理员手动隐藏'"
                    :tone="item.source === 'auto_api' ? 'warning' : 'neutral'"
                  />
                  <span class="typescale-label-sm text-on-surface-variant">#{{ item.target_id }}</span>
                  <span class="truncate typescale-title-sm font-medium text-on-surface">{{ item.title }}</span>
                </div>

                <p
                  v-if="item.snippet"
                  class="line-clamp-3 whitespace-pre-wrap break-words rounded-lg bg-surface-container-low px-3 py-2 typescale-body-sm text-on-surface"
                >
                  {{ item.snippet }}
                </p>

                <div class="flex flex-wrap items-center gap-2 typescale-label-sm text-on-surface-variant">
                  <span>作者：{{ item.author_nickname }}</span>
                  <MStatusPill
                    icon-only
                    :badge="item.author_badge_kind"
                    :label="item.author_badge"
                    :role="item.author_role"
                  />
                  <template v-if="item.parent_title">
                    <span>· 所属：{{ item.parent_title }}</span>
                  </template>
                  <span>· 隐藏于：{{ formatDateTime(item.hidden_at || item.created_at) }}</span>
                </div>

                <p v-if="item.reason" class="typescale-body-sm text-warning">
                  <span class="font-medium">原因/触发详情：</span>{{ item.reason }}
                </p>
              </div>
            </div>

            <div class="flex shrink-0 items-center justify-end gap-1.5 pl-8 sm:pl-0">
              <MButton
                variant="tonal"
                size="xs"
                icon="restore"
                @click="openRestore(item)"
              >
                恢复可见
              </MButton>
              <MButton
                variant="text"
                size="xs"
                tone="error"
                icon="delete"
                @click="openDelete(item)"
              >
                永久删除
              </MButton>
            </div>
          </li>
        </ul>

        <div v-if="hiddenPageCount > 1" class="flex justify-center border-t border-outline-variant/40 py-3">
          <MPagination v-model:page="hiddenPage" :page-count="hiddenPageCount" />
        </div>
      </MCard>
    </template>

    <!-- Tab 2: 审核与处理日志 -->
    <template v-else>
      <MCard variant="outlined" padding="none">
        <MDataTableToolbar
          title="审核与状态变更日志"
          :subtitle="`共 ${logsTotal} 条审计记录`"
        >
          <template #actions>
            <div class="flex flex-wrap items-center gap-2">
              <div class="w-40">
                <MSelect
                  v-model="logTypeFilter"
                  :options="[
                    { value: '', label: '全部对象' },
                    { value: 'material', label: '学习资料' },
                    { value: 'comment', label: '资料评论' },
                    { value: 'dynamic', label: '校园动态' },
                    { value: 'dynamic_comment', label: '动态评论' },
                    { value: 'collection', label: '学习合集' },
                  ]"
                />
              </div>
              <div class="w-36">
                <MSelect
                  v-model="logActionFilter"
                  :options="[
                    { value: '', label: '全部操作' },
                    { value: 'hide', label: '临时隐藏' },
                    { value: 'restore', label: '恢复可见' },
                    { value: 'delete', label: '永久删除' },
                    { value: 'mark_outdated', label: '标记过时' },
                    { value: 'unmark_outdated', label: '取消过时' },
                  ]"
                />
              </div>
              <div class="w-52">
                <MTextField
                  :model-value="logSearchDraft"
                  leading-icon="search"
                  placeholder="搜索对象、操作人或原因..."
                  @update:model-value="onLogSearch"
                />
              </div>
              <MButton variant="text" size="xs" icon="refresh" :loading="logsLoading" @click="loadLogs">
                刷新
              </MButton>
            </div>
          </template>
        </MDataTableToolbar>

        <MBanner v-if="logsError" tone="error">{{ logsError }}</MBanner>

        <MDataTable
          :columns="logColumns"
          :rows="logs"
          :loading="logsLoading"
          empty-title="暂无操作日志"
          empty-description="尚未记录任何隐藏、恢复、删除或过时标记操作"
        >
          <template #cell-created_at="{ row }">
            <span class="whitespace-nowrap typescale-body-sm tabular-nums text-on-surface-variant">
              {{ formatDateTime(row.created_at) }}
            </span>
          </template>

          <template #cell-action="{ row }">
            <MTag
              :label="ACTION_LABELS[row.action]?.label || row.action"
              :tone="ACTION_LABELS[row.action]?.tone || 'neutral'"
            />
          </template>

          <template #cell-target_type="{ row }">
            <div class="space-y-0.5">
              <div class="flex items-center gap-1.5">
                <MTag
                  :label="targetLabel(row.target_type)"
                  :tone="targetTone(row.target_type)"
                />
                <span class="typescale-label-sm text-on-surface-variant">#{{ row.target_id }}</span>
              </div>
              <p class="max-w-xs truncate typescale-body-sm text-on-surface" :title="row.target_snapshot">
                {{ row.target_snapshot || '-' }}
              </p>
            </div>
          </template>

          <template #cell-operator_name="{ row }">
            <div class="typescale-body-sm">
              <p class="text-on-surface">{{ row.operator_name || '系统' }}</p>
              <p class="typescale-label-sm text-on-surface-variant">
                {{ row.source === 'auto_api' ? 'AI 自动规则' : row.source === 'report_resolve' ? '举报处置' : row.source === 'appeal_approve' ? '申诉通过' : '管理后台' }}
              </p>
            </div>
          </template>

          <template #cell-reason="{ row }">
            <p class="max-w-sm whitespace-pre-wrap break-words typescale-body-sm text-on-surface-variant">
              {{ row.reason || '-' }}
            </p>
          </template>
        </MDataTable>

        <div v-if="logsPageCount > 1" class="flex justify-center border-t border-outline-variant/40 py-3">
          <MPagination v-model:page="logsPage" :page-count="logsPageCount" />
        </div>
      </MCard>
    </template>

    <!-- 恢复可见弹窗 -->
    <MDialog
      :open="Boolean(restoreTarget)"
      size="sm"
      title="恢复为正常可见"
      icon="restore"
      @update:open="!$event && (restoreTarget = null)"
    >
      <div v-if="restoreTarget" class="space-y-4">
        <p class="typescale-body-md text-on-surface">
          确定将
          <strong class="font-medium">{{ TARGET_LABELS[restoreTarget.target_type] }} #{{ restoreTarget.target_id }}</strong>
          恢复为所有用户公开可见状态吗？
        </p>
        <MTextarea
          v-model="restoreNote"
          label="审核恢复说明（将记入日志）"
          :rows="2"
          :maxlength="255"
        />
        <label
          v-if="restoreTarget.target_type === 'comment' || restoreTarget.target_type === 'dynamic_comment'"
          class="flex cursor-pointer items-center gap-2 typescale-body-sm text-on-surface-variant"
        >
          <MCheckbox v-model="restoreGrantImmune" />
          <span>同时标记为「已人工审核豁免」，后续不再触发自动屏蔽</span>
        </label>
      </div>
      <template #actions>
        <MButton variant="text" :disabled="restoreBusy" @click="restoreTarget = null">取消</MButton>
        <MButton variant="filled" icon="restore" :loading="restoreBusy" @click="submitRestore">
          确认恢复
        </MButton>
      </template>
    </MDialog>

    <!-- 批量恢复弹窗 -->
    <MDialog
      :open="batchRestoreOpen"
      size="sm"
      title="批量恢复可见"
      icon="restore"
      @update:open="!$event && (batchRestoreOpen = false)"
    >
      <div class="space-y-3">
        <p class="typescale-body-md text-on-surface">
          将已选的 {{ selectedKeys.length }} 项临时隐藏内容统一恢复为正常可见？
        </p>
        <MTextarea
          v-model="batchRestoreNote"
          label="批量恢复说明（可选）"
          :rows="2"
          :maxlength="255"
        />
      </div>
      <template #actions>
        <MButton variant="text" :disabled="batchRestoreBusy" @click="batchRestoreOpen = false">取消</MButton>
        <MButton variant="filled" icon="restore" :loading="batchRestoreBusy" @click="submitBatchRestore">
          确认批量恢复
        </MButton>
      </template>
    </MDialog>

    <!-- 永久删除弹窗 -->
    <MDialog
      :open="Boolean(deleteTarget)"
      size="sm"
      title="确认永久删除"
      icon="delete"
      @update:open="!$event && (deleteTarget = null)"
    >
      <div v-if="deleteTarget" class="space-y-3">
        <MBanner tone="warning" title="不可恢复操作">
          永久删除后，该{{ TARGET_LABELS[deleteTarget.target_type] }}（若为学习资料将同时清理底层存储与配额）将无法恢复。
        </MBanner>
        <MTextarea
          v-model="deleteNote"
          label="删除原因备注（可选，记入审计日志）"
          :rows="2"
          :maxlength="255"
        />
      </div>
      <template #actions>
        <MButton variant="text" :disabled="deleteBusy" @click="deleteTarget = null">取消</MButton>
        <MButton variant="filled" tone="error" icon="delete" :loading="deleteBusy" @click="submitDelete">
          永久删除
        </MButton>
      </template>
    </MDialog>
  </div>
</template>
