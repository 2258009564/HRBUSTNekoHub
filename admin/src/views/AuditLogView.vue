<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { listAuditLogs } from '../api/admin'
import { usePagedList } from '../composables/usePagedList'
import {
  MButton,
  MCard,
  MDataTable,
  MDataTableToolbar,
  MDialog,
  MIcon,
  MPagination,
  MSearchBar,
  MSelect,
  MTextField,
  MTag,
  useSnackbar,
  type MDataTableColumn,
} from '../m3'
import type { AuditLogItem } from '../types'
import {
  auditActionLabel,
  auditActionOptions,
  auditCategoryLabel,
  auditCategoryOptions,
  auditResultLabel,
  auditResultOptions,
} from '../utils/audit'
import { formatDateTime } from '../utils/format'

const snackbar = useSnackbar()

const search = ref('')
const category = ref('')
const action = ref('')
const result = ref('')
const from = ref('')
const to = ref('')

const list = usePagedList<AuditLogItem>(listAuditLogs, {
  extraParams: () => ({
    category: category.value,
    action: action.value,
    result: result.value,
    from: from.value,
    to: to.value,
  }),
  onError: (error) => snackbar.error((error as Error).message || '加载审计日志失败'),
})

const columns: MDataTableColumn[] = [
  { key: 'created_at', label: '时间', sortable: true, width: '170px' },
  { key: 'category', label: '分类', width: '110px' },
  { key: 'action', label: '动作', width: '190px' },
  { key: 'actor_name', label: '操作人', width: '140px' },
  { key: 'target_label', label: '目标' },
  { key: 'result', label: '结果', width: '90px' },
  { key: 'ip', label: 'IP', width: '200px' },
]

const detailOpen = ref(false)
const active = ref<AuditLogItem | null>(null)

const prettyDetail = computed(() => {
  const raw = active.value?.detail
  if (!raw) return '无附加详情'
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
})

function resultTone(value: string): 'success' | 'warning' | 'error' | 'neutral' {
  if (value === 'success') return 'success'
  if (value === 'denied') return 'warning'
  if (value === 'failure') return 'error'
  return 'neutral'
}

function applyFilters() {
  list.setPage(1)
}

function openDetail(row: AuditLogItem) {
  active.value = row
  detailOpen.value = true
}

onMounted(() => list.load())
</script>

<template>
  <div class="space-y-4">
    <MDataTableToolbar title="审计日志" :count="list.total.value">
      <template #filters>
        <MSearchBar
          v-model="search"
          class="h-10 w-full sm:w-72"
          placeholder="搜索动作、原因、目标或操作人..."
          @submit="list.setQuery($event)"
        />
        <MSelect
          v-model="category"
          :options="auditCategoryOptions"
          label="分类"
          class="w-full sm:w-36"
          @update:model-value="applyFilters"
        />
        <MSelect
          v-model="action"
          :options="auditActionOptions"
          label="动作"
          searchable
          class="w-full sm:w-56"
          @update:model-value="applyFilters"
        />
        <MSelect
          v-model="result"
          :options="auditResultOptions"
          label="结果"
          class="w-full sm:w-32"
          @update:model-value="applyFilters"
        />
        <MTextField v-model="from" type="date" label="开始日期" class="w-full sm:w-40" @update:model-value="applyFilters" />
        <MTextField v-model="to" type="date" label="结束日期" class="w-full sm:w-40" @update:model-value="applyFilters" />
        <MButton variant="outlined" size="s" icon="refresh" :loading="list.loading.value" @click="list.refresh()">
          刷新
        </MButton>
      </template>
    </MDataTableToolbar>

    <MDataTable
      :rows="list.items.value"
      :columns="columns"
      :loading="list.loading.value"
      :sort-by="list.sortBy.value"
      :sort-order="list.order.value"
      empty-title="暂无审计记录"
      empty-description="登录、管理操作与用户关键动作会实时写入这里"
      aria-label="审计日志列表"
      @sort="list.setSort($event.key, $event.order)"
    >
      <template #cell-created_at="{ row }">
        <span class="tabular-nums text-on-surface-variant">{{ formatDateTime(row.created_at) }}</span>
      </template>
      <template #cell-category="{ row }">
        <MTag :label="auditCategoryLabel(row.category)" :tone="row.category === 'admin' ? 'primary' : 'neutral'" />
      </template>
      <template #cell-action="{ row }">
        <div class="font-medium text-on-surface">{{ auditActionLabel(row.action) }}</div>
        <div class="font-mono typescale-label-sm text-on-surface-variant">{{ row.action }}</div>
      </template>
      <template #cell-actor_name="{ row }">
        <span v-if="row.actor_name">{{ row.actor_name }}</span>
        <span v-else class="text-on-surface-variant">游客 / 未登录</span>
      </template>
      <template #cell-target_label="{ row }">
        <span v-if="row.target_label" class="line-clamp-2">{{ row.target_label }}</span>
        <span v-else class="text-on-surface-variant">
          {{ row.target_type || '—' }}<template v-if="row.target_id"> #{{ row.target_id }}</template>
        </span>
      </template>
      <template #cell-result="{ row }">
        <MTag :label="auditResultLabel(row.result)" :tone="resultTone(row.result)" />
      </template>
      <template #cell-ip="{ row }">
        <div class="font-mono typescale-label-sm text-on-surface-variant">{{ row.ip || '—' }}</div>
        <div v-if="row.ip_location" class="line-clamp-1 typescale-label-sm text-on-surface-variant">
          {{ row.ip_location }}
        </div>
      </template>
      <template #row-actions="{ row }">
        <MButton variant="text" size="s" icon="visibility" @click="openDetail(row as AuditLogItem)">详情</MButton>
      </template>
    </MDataTable>

    <MPagination
      :page="list.page.value"
      :page-count="list.pageCount.value"
      aria-label="审计日志分页"
      @update:page="list.setPage($event)"
    />

    <MDialog
      v-model:open="detailOpen"
      :title="active ? auditActionLabel(active.action) : '审计详情'"
      size="lg"
    >
      <div v-if="active" class="space-y-3">
        <MCard variant="outlined" class="space-y-2">
          <div class="flex flex-wrap items-center gap-2">
            <MTag :label="auditResultLabel(active.result)" :tone="resultTone(active.result)" />
            <span class="typescale-body-sm text-on-surface-variant">{{ formatDateTime(active.created_at) }}</span>
          </div>
          <div class="grid grid-cols-1 gap-2 typescale-body-sm sm:grid-cols-2">
            <div><span class="text-on-surface-variant">操作人：</span>{{ active.actor_name || '—' }}</div>
            <div><span class="text-on-surface-variant">角色：</span>{{ active.actor_role || '—' }}</div>
            <div><span class="text-on-surface-variant">目标：</span>{{ active.target_type || '—' }} #{{ active.target_id || 0 }}</div>
            <div><span class="text-on-surface-variant">IP：</span>{{ active.ip || '—' }}</div>
            <div><span class="text-on-surface-variant">IP 归属地：</span>{{ active.ip_location || '—' }}</div>
            <div class="sm:col-span-2"><span class="text-on-surface-variant">原因：</span>{{ active.reason || '—' }}</div>
            <div class="sm:col-span-2 break-all">
              <span class="text-on-surface-variant">Request ID：</span>{{ active.request_id || '—' }}
            </div>
            <div class="sm:col-span-2 break-all">
              <span class="text-on-surface-variant">User-Agent：</span>{{ active.user_agent || '—' }}
            </div>
          </div>
        </MCard>
        <div>
          <div class="mb-1.5 flex items-center gap-1.5 typescale-label-lg text-on-surface-variant">
            <MIcon name="data_object" :size="18" />
            附加详情
          </div>
          <pre class="max-h-72 overflow-auto rounded-2xl bg-surface-container-low p-3 font-mono typescale-body-sm text-on-surface">{{ prettyDetail }}</pre>
        </div>
      </div>
      <template #actions>
        <MButton variant="text" @click="detailOpen = false">关闭</MButton>
      </template>
    </MDialog>
  </div>
</template>
