<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { listUsers, setUserBanned, setUserVerified } from '../api/admin'
import { usePagedList } from '../composables/usePagedList'
import {
  MButton,
  MDataTable,
  MDataTableToolbar,
  MDialog,
  MPagination,
  MSearchBar,
  MStatusPill,
  useDebouncedFn,
  useSnackbar,
  type MDataTableColumn,
} from '../m3'
import { useAdminAuthStore } from '../stores/auth'
import type { User } from '../types'
import { formatDateTime } from '../utils/format'

const snackbar = useSnackbar()
const auth = useAdminAuthStore()

const list = usePagedList<User>(listUsers, {
  onError: (error) => snackbar.error((error as Error).message || '加载用户列表失败'),
})

const search = ref('')
const debouncedSearch = useDebouncedFn(() => list.setQuery(search.value), 300)

const confirm = ref<{
  open: boolean
  user: User | null
  kind: 'verify' | 'ban'
  submitting: boolean
}>({ open: false, user: null, kind: 'verify', submitting: false })

const columns: MDataTableColumn[] = [
  { key: 'nickname', label: '用户', sortable: true },
  { key: 'role', label: '角色' },
  { key: 'badge_label', label: '当前徽章' },
  { key: 'created_at', label: '注册时间', sortable: true, width: '168px' },
]

function ask(user: User, kind: 'verify' | 'ban') {
  confirm.value = { open: true, user, kind, submitting: false }
}

async function submit() {
  const target = confirm.value.user
  if (!target) return
  confirm.value.submitting = true
  try {
    if (confirm.value.kind === 'verify') {
      await setUserVerified(target.id, !target.is_verified)
      snackbar.show(target.is_verified ? '已撤销认证' : '已授予认证徽章')
    } else {
      await setUserBanned(target.id, !target.is_banned)
      snackbar.show(target.is_banned ? '已解除禁言' : '已禁言（保留下载与历史资料）')
    }
    confirm.value.open = false
    await list.refresh()
  } catch (error) {
    snackbar.error((error as Error).message || '操作失败')
  } finally {
    confirm.value.submitting = false
  }
}

onMounted(() => list.load())
</script>

<template>
  <div class="space-y-4">
    <MDataTableToolbar title="用户认证与禁言" :count="list.total.value">
      <template #filters>
        <MSearchBar
          v-model="search"
          class="h-10 w-full sm:w-80"
          placeholder="搜索用户邮箱或昵称..."
          @update:model-value="debouncedSearch.run()"
          @submit="list.setQuery($event)"
        />
      </template>
    </MDataTableToolbar>

    <MDataTable
      :rows="list.items.value"
      :columns="columns"
      :loading="list.loading.value"
      :sort-by="list.sortBy.value"
      :sort-order="list.order.value"
      empty-title="暂无用户"
      aria-label="用户列表"
      @sort="list.setSort($event.key, $event.order)"
    >
      <template #cell-nickname="{ row }">
        <div class="font-medium text-on-surface">{{ row.nickname }}</div>
        <div class="typescale-body-sm text-on-surface-variant">{{ row.email }}</div>
      </template>

      <template #cell-role="{ row }">
        <span class="typescale-body-md">{{ row.role === 'admin' ? '管理员' : '普通用户' }}</span>
      </template>

      <template #cell-badge_label="{ row }">
        <MStatusPill :badge="row.badge" :label="row.badge_label" />
      </template>

      <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>

      <template #row-actions="{ row }">
        <div class="flex justify-end gap-1">
          <MButton
            variant="text"
            size="s"
            :icon="row.is_verified ? 'remove_moderator' : 'verified'"
            @click="ask(row as User, 'verify')"
          >
            {{ row.is_verified ? '撤销认证' : '手动认证' }}
          </MButton>
          <MButton
            v-if="row.role !== 'admin'"
            variant="text"
            size="s"
            :tone="row.is_banned ? 'primary' : 'error'"
            :icon="row.is_banned ? 'lock_open' : 'block'"
            @click="ask(row as User, 'ban')"
          >
            {{ row.is_banned ? '解除禁言' : '禁言封号' }}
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

    <MDialog
      v-model:open="confirm.open"
      :title="confirm.kind === 'verify' ? (confirm.user?.is_verified ? '撤销认证' : '授予认证') : confirm.user?.is_banned ? '解除禁言' : '禁言封号'"
      :icon="confirm.kind === 'verify' ? 'verified' : 'block'"
    >
      <p v-if="confirm.user">
        确认对 <strong>{{ confirm.user.nickname }}</strong>（{{ confirm.user.email }}）执行
        <template v-if="confirm.kind === 'verify'">
          {{ confirm.user.is_verified ? '撤销认证徽章（将无法上传资料）' : '授予认证徽章（可上传资料）' }}
        </template>
        <template v-else>
          {{ confirm.user.is_banned ? '解除禁言（恢复上传权限）' : '禁言（无法上传，仍可下载）' }}
        </template>
        ？
      </p>

      <template #actions>
        <MButton variant="text" @click="confirm.open = false">取消</MButton>
        <MButton
          variant="filled"
          :tone="confirm.kind === 'ban' && !confirm.user?.is_banned ? 'error' : 'primary'"
          :loading="confirm.submitting"
          @click="submit"
        >
          确认
        </MButton>
      </template>
    </MDialog>
  </div>
</template>
