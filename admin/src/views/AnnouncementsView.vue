<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  createAdminAnnouncement,
  deleteAdminAnnouncement,
  listAdminAnnouncements,
  listAdminSentNotifications,
  listUsers,
  sendAdminNotification,
  updateAdminAnnouncement,
} from '../api/admin'
import {
  MButton,
  MCard,
  MChip,
  MDialog,
  MEmptyState,
  MIcon,
  MIconButton,
  MPagination,
  MSegmentedButton,
  MSelect,
  MSkeleton,
  MSwitch,
  MTabs,
  MTag,
  MTextarea,
  MTextField,
  useSnackbar,
  type MTabItem,
} from '../m3'
import type {
  AdminSentNotificationItem,
  AnnouncementItem,
  AnnouncementLevel,
  User,
} from '../types'
import { formatDateTime } from '../utils/format'

const snackbar = useSnackbar()

const activeTab = ref<'announcements' | 'inbox'>('announcements')
const tabs: MTabItem[] = [
  { value: 'announcements', label: '平台公告管理', icon: 'campaign' },
  { value: 'inbox', label: '发送官方站内信', icon: 'mail' },
]

// --- 公告管理 ---
const annKeyword = ref('')
const annFilter = ref<'all' | 'published' | 'draft'>('all')
const annFilterOptions = [
  { value: 'all', label: '全部' },
  { value: 'published', label: '已发布' },
  { value: 'draft', label: '草稿/下线' },
]
const annPage = ref(1)
const annPageSize = 15
const annTotal = ref(0)
const announcements = ref<AnnouncementItem[]>([])
const annLoading = ref(false)

async function fetchAnnouncements() {
  annLoading.value = true
  try {
    const isPublished =
      annFilter.value === 'published' ? 'true' : annFilter.value === 'draft' ? 'false' : ''
    const res = await listAdminAnnouncements({
      page: annPage.value,
      pageSize: annPageSize,
      q: annKeyword.value,
      is_published: isPublished,
    })
    announcements.value = res.items ?? []
    annTotal.value = res.total ?? 0
  } catch (err) {
    snackbar.show((err as Error).message || '加载公告失败')
  } finally {
    annLoading.value = false
  }
}

watch(annFilter, () => {
  annPage.value = 1
  void fetchAnnouncements()
})

const editorOpen = ref(false)
const editorSaving = ref(false)
const editingId = ref<number | null>(null)
const formTitle = ref('')
const formContent = ref('')
const formLevel = ref<AnnouncementLevel>('info')
const formPinned = ref(false)
const formPublished = ref(true)

const levelOptions = [
  { value: 'info', label: '普通通知' },
  { value: 'feature', label: '功能更新' },
  { value: 'important', label: '重要公告' },
]

function openCreateDialog() {
  editingId.value = null
  formTitle.value = ''
  formContent.value = ''
  formLevel.value = 'info'
  formPinned.value = false
  formPublished.value = true
  editorOpen.value = true
}

function openEditDialog(item: AnnouncementItem) {
  editingId.value = item.id
  formTitle.value = item.title
  formContent.value = item.content
  formLevel.value = item.level || 'info'
  formPinned.value = item.is_pinned
  formPublished.value = item.is_published
  editorOpen.value = true
}

async function saveAnnouncement() {
  if (!formTitle.value.trim() || !formContent.value.trim()) {
    snackbar.show('请填写公告标题与正文')
    return
  }
  editorSaving.value = true
  try {
    const payload = {
      title: formTitle.value.trim(),
      content: formContent.value.trim(),
      level: formLevel.value,
      is_pinned: formPinned.value,
      is_published: formPublished.value,
    }
    if (editingId.value) {
      await updateAdminAnnouncement(editingId.value, payload)
      snackbar.show('公告已更新')
    } else {
      await createAdminAnnouncement(payload)
      snackbar.show(formPublished.value ? '公告已发布' : '公告已保存为草稿')
    }
    editorOpen.value = false
    await fetchAnnouncements()
  } catch (err) {
    snackbar.show((err as Error).message || '保存公告失败')
  } finally {
    editorSaving.value = false
  }
}

async function togglePinned(item: AnnouncementItem) {
  try {
    await updateAdminAnnouncement(item.id, { is_pinned: !item.is_pinned })
    snackbar.show(!item.is_pinned ? '已置顶' : '已取消置顶')
    await fetchAnnouncements()
  } catch (err) {
    snackbar.show((err as Error).message || '操作失败')
  }
}

async function togglePublished(item: AnnouncementItem) {
  try {
    await updateAdminAnnouncement(item.id, { is_published: !item.is_published })
    snackbar.show(!item.is_published ? '公告已发布' : '公告已下线')
    await fetchAnnouncements()
  } catch (err) {
    snackbar.show((err as Error).message || '操作失败')
  }
}

const deletingTarget = ref<AnnouncementItem | null>(null)
const deletingBusy = ref(false)

async function confirmDeleteAnnouncement() {
  if (!deletingTarget.value) return
  deletingBusy.value = true
  try {
    await deleteAdminAnnouncement(deletingTarget.value.id)
    snackbar.show('公告已删除')
    deletingTarget.value = null
    await fetchAnnouncements()
  } catch (err) {
    snackbar.show((err as Error).message || '删除失败')
  } finally {
    deletingBusy.value = false
  }
}

function levelLabel(level: AnnouncementLevel): string {
  switch (level) {
    case 'important':
      return '重要公告'
    case 'feature':
      return '功能更新'
    default:
      return '普通通知'
  }
}

function levelTone(level: AnnouncementLevel): 'error' | 'primary' | 'neutral' {
  switch (level) {
    case 'important':
      return 'error'
    case 'feature':
      return 'primary'
    default:
      return 'neutral'
  }
}

// --- 定向发送官方站内信 ---
const userSearchQuery = ref('')
const userSearchResults = ref<User[]>([])
const userSearching = ref(false)
const selectedRecipients = ref<User[]>([])
const noticeTitle = ref('')
const noticeContent = ref('')
const sendingNotice = ref(false)

const sentPage = ref(1)
const sentPageSize = 15
const sentTotal = ref(0)
const sentItems = ref<AdminSentNotificationItem[]>([])
const sentLoading = ref(false)

async function searchUsers() {
  const q = userSearchQuery.value.trim()
  if (!q) {
    userSearchResults.value = []
    return
  }
  userSearching.value = true
  try {
    const res = await listUsers({ page: 1, pageSize: 10, q })
    userSearchResults.value = res.items ?? []
  } catch (err) {
    snackbar.show((err as Error).message || '搜索用户失败')
  } finally {
    userSearching.value = false
  }
}

function addRecipient(user: User) {
  if (selectedRecipients.value.some((u) => u.id === user.id)) return
  if (selectedRecipients.value.length >= 100) {
    snackbar.show('单次最多选择 100 名接收用户')
    return
  }
  selectedRecipients.value.push(user)
}

function removeRecipient(uid: number) {
  selectedRecipients.value = selectedRecipients.value.filter((u) => u.id !== uid)
}

const canSendNotice = computed(
  () =>
    selectedRecipients.value.length > 0 &&
    noticeTitle.value.trim().length > 0 &&
    noticeContent.value.trim().length > 0 &&
    !sendingNotice.value,
)

async function submitNotice() {
  if (!canSendNotice.value) return
  sendingNotice.value = true
  try {
    const res = await sendAdminNotification({
      recipient_ids: selectedRecipients.value.map((u) => u.id),
      title: noticeTitle.value.trim(),
      content: noticeContent.value.trim(),
    })
    snackbar.show(`已成功发送给 ${res.sent_count} 名用户`)
    selectedRecipients.value = []
    noticeTitle.value = ''
    noticeContent.value = ''
    userSearchResults.value = []
    userSearchQuery.value = ''
    sentPage.value = 1
    await fetchSentNotifications()
  } catch (err) {
    snackbar.show((err as Error).message || '发送站内信失败')
  } finally {
    sendingNotice.value = false
  }
}

async function fetchSentNotifications() {
  sentLoading.value = true
  try {
    const res = await listAdminSentNotifications({
      page: sentPage.value,
      pageSize: sentPageSize,
    })
    sentItems.value = res.items ?? []
    sentTotal.value = res.total ?? 0
  } catch (err) {
    snackbar.show((err as Error).message || '加载发送记录失败')
  } finally {
    sentLoading.value = false
  }
}

watch(activeTab, (tab) => {
  if (tab === 'inbox' && sentItems.value.length === 0) {
    void fetchSentNotifications()
  }
})

onMounted(() => {
  void fetchAnnouncements()
})
</script>

<template>
  <div class="space-y-4">
    <MTabs v-model="activeTab" :items="tabs" variant="primary" />

    <!-- Tab 1: 平台公告管理 -->
    <section v-if="activeTab === 'announcements'" class="space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-2">
          <MSegmentedButton
            v-model="annFilter"
            :items="annFilterOptions"
            density="compact"
          />
          <MTextField
            v-model="annKeyword"
            placeholder="搜索标题或正文..."
            class="w-60"
            @keyup.enter="() => { annPage = 1; fetchAnnouncements() }"
          />
          <MButton
            variant="tonal"
            size="s"
            icon="search"
            @click="() => { annPage = 1; fetchAnnouncements() }"
          >
            搜索
          </MButton>
        </div>

        <MButton variant="filled" icon="add" @click="openCreateDialog">
          发布公告
        </MButton>
      </div>

      <div v-if="annLoading" class="space-y-3">
        <MSkeleton v-for="i in 3" :key="i" height="96px" rounded="16px" />
      </div>

      <MEmptyState
        v-else-if="announcements.length === 0"
        icon="campaign"
        title="暂无公告"
        description="点击右上角「发布公告」向全站用户推送重要通知。"
      />

      <div v-else class="space-y-3">
        <MCard v-for="item in announcements" :key="item.id" variant="outlined" class="p-4">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-2">
                <MTag v-if="item.is_pinned" tone="warning" size="sm" icon="push_pin">置顶</MTag>
                <MTag :tone="item.is_published ? 'success' : 'neutral'" size="sm">
                  {{ item.is_published ? '已发布' : '草稿/已下线' }}
                </MTag>
                <MTag :tone="levelTone(item.level)" size="sm">
                  {{ levelLabel(item.level) }}
                </MTag>
                <h3 class="typescale-title-md font-medium text-on-surface">
                  {{ item.title }}
                </h3>
              </div>
              <p class="mt-2 whitespace-pre-wrap typescale-body-md text-on-surface-variant">
                {{ item.content }}
              </p>
              <p class="mt-2 typescale-label-sm text-on-surface-variant">
                创建于 {{ formatDateTime(item.created_at) }}
                <span v-if="item.published_at"> · 发布于 {{ formatDateTime(item.published_at) }}</span>
              </p>
            </div>

            <div class="flex shrink-0 flex-wrap items-center gap-1">
              <MButton variant="text" size="xs" icon="push_pin" @click="togglePinned(item)">
                {{ item.is_pinned ? '取消置顶' : '置顶' }}
              </MButton>
              <MButton
                variant="text"
                size="xs"
                :icon="item.is_published ? 'visibility_off' : 'visibility'"
                @click="togglePublished(item)"
              >
                {{ item.is_published ? '下线' : '发布' }}
              </MButton>
              <MIconButton icon="edit" size="s" aria-label="编辑" @click="openEditDialog(item)" />
              <MIconButton
                icon="delete_outline"
                size="s"
                tone="error"
                aria-label="删除"
                @click="deletingTarget = item"
              />
            </div>
          </div>
        </MCard>
      </div>

      <MPagination
        v-if="annTotal > annPageSize"
        :page="annPage"
        :page-count="Math.ceil(annTotal / annPageSize)"
        @update:page="(p) => { annPage = p; fetchAnnouncements() }"
      />
    </section>

    <!-- Tab 2: 定向发送官方站内信 -->
    <section v-else class="grid gap-4 lg:grid-cols-12">
      <MCard variant="outlined" class="space-y-4 p-5 lg:col-span-5">
        <div class="flex items-center gap-2">
          <MIcon name="mail" :size="20" class="text-primary" />
          <h2 class="typescale-title-md font-medium">发送单向官方站内信</h2>
        </div>
        <p class="typescale-body-sm text-on-surface-variant">
          仅支持向指定用户发送单向系统通知（不可回复）。全站通知请使用「平台公告管理」。
        </p>

        <div class="space-y-2">
          <label class="block typescale-label-md font-medium">搜索并添加接收用户</label>
          <div class="flex gap-2">
            <MTextField
              v-model="userSearchQuery"
              placeholder="输入昵称或邮箱搜索..."
              class="flex-1"
              @keyup.enter="searchUsers"
            />
            <MButton variant="tonal" :loading="userSearching" @click="searchUsers">
              搜索
            </MButton>
          </div>

          <div v-if="userSearchResults.length > 0" class="max-h-40 space-y-1 overflow-y-auto rounded-xl border border-outline-variant/60 p-2">
            <button
              v-for="u in userSearchResults"
              :key="u.id"
              type="button"
              class="flex w-full cursor-pointer items-center justify-between rounded-lg px-2.5 py-1.5 text-left hover:bg-on-surface/8"
              @click="addRecipient(u)"
            >
              <span class="truncate typescale-body-sm">
                <strong>{{ u.nickname }}</strong>
                <span class="ml-1.5 text-on-surface-variant">{{ u.email }}</span>
              </span>
              <MIcon name="add" :size="18" class="shrink-0 text-primary" />
            </button>
          </div>

          <div v-if="selectedRecipients.length > 0" class="flex flex-wrap gap-1.5 pt-1">
            <MChip
              v-for="u in selectedRecipients"
              :key="u.id"
              variant="input"
              removable
              @remove="removeRecipient(u.id)"
            >
              {{ u.nickname }} (#{{ u.id }})
            </MChip>
          </div>
        </div>

        <MTextField
          v-model="noticeTitle"
          label="通知标题"
          placeholder="例如：资料奖励发放提醒 / 账号异常核查通知"
          :maxlength="160"
        />

        <MTextarea
          v-model="noticeContent"
          label="通知正文"
          placeholder="请输入单向官方站内信内容..."
          :rows="4"
        />

        <div class="flex justify-end">
          <MButton
            variant="filled"
            icon="send"
            :disabled="!canSendNotice"
            :loading="sendingNotice"
            @click="submitNotice"
          >
            发送站内信
          </MButton>
        </div>
      </MCard>

      <MCard variant="outlined" class="space-y-4 p-5 lg:col-span-7">
        <div class="flex items-center justify-between">
          <h2 class="typescale-title-md font-medium">已发送官方站内信记录</h2>
          <MButton variant="text" size="s" icon="refresh" @click="fetchSentNotifications">刷新</MButton>
        </div>

        <div v-if="sentLoading" class="space-y-2">
          <MSkeleton v-for="i in 4" :key="i" height="72px" rounded="12px" />
        </div>

        <MEmptyState
          v-else-if="sentItems.length === 0"
          icon="inbox"
          title="暂无发送记录"
          description="管理员发送的定向站内信记录将展示在此处。"
        />

        <div v-else class="space-y-2.5">
          <div
            v-for="item in sentItems"
            :key="item.id"
            class="rounded-xl border border-outline-variant/50 p-3"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <span class="typescale-title-sm font-medium">{{ item.title }}</span>
                <MTag :tone="item.is_read ? 'success' : 'neutral'" size="sm">
                  {{ item.is_read ? '已读' : '未读' }}
                </MTag>
              </div>
              <span class="typescale-label-sm text-on-surface-variant">
                {{ formatDateTime(item.created_at) }}
              </span>
            </div>
            <p class="mt-1 typescale-body-sm text-on-surface-variant">
              接收用户：{{ item.recipient_nickname || `用户 #${item.recipient_id}` }}
              <span v-if="item.recipient_email">（{{ item.recipient_email }}）</span>
            </p>
            <p class="mt-1 whitespace-pre-wrap typescale-body-sm text-on-surface">
              {{ item.content }}
            </p>
          </div>
        </div>

        <MPagination
          v-if="sentTotal > sentPageSize"
          :page="sentPage"
          :page-count="Math.ceil(sentTotal / sentPageSize)"
          @update:page="(p) => { sentPage = p; fetchSentNotifications() }"
        />
      </MCard>
    </section>

    <!-- 新建/编辑公告弹窗 -->
    <MDialog
      :open="editorOpen"
      :title="editingId ? '编辑公告' : '发布平台公告'"
      icon="campaign"
      max-width="560px"
      @update:open="(v) => { editorOpen = v }"
    >
      <div class="space-y-4">
        <MTextField
          v-model="formTitle"
          label="公告标题"
          placeholder="请输入公告标题"
          :maxlength="160"
        />
        <MSelect
          v-model="formLevel"
          label="公告等级"
          :options="levelOptions"
        />
        <MTextarea
          v-model="formContent"
          label="公告正文"
          placeholder="支持多行文本，将原样换行展示给用户"
          :rows="6"
        />
        <div class="flex flex-wrap items-center gap-6">
          <label class="inline-flex cursor-pointer items-center gap-2 typescale-body-md">
            <MSwitch v-model="formPinned" />
            <span>置顶展示</span>
          </label>
          <label class="inline-flex cursor-pointer items-center gap-2 typescale-body-md">
            <MSwitch v-model="formPublished" />
            <span>立即发布</span>
          </label>
        </div>
      </div>
      <template #actions>
        <MButton variant="text" @click="editorOpen = false">取消</MButton>
        <MButton variant="filled" :loading="editorSaving" @click="saveAnnouncement">
          {{ editingId ? '保存修改' : '确认发布' }}
        </MButton>
      </template>
    </MDialog>

    <!-- 删除确认弹窗 -->
    <MDialog
      :open="!!deletingTarget"
      title="删除公告"
      icon="delete_outline"
      @update:open="(v) => { if (!v) deletingTarget = null }"
    >
      <p class="typescale-body-md">
        确定要删除公告「<strong>{{ deletingTarget?.title }}</strong>」吗？删除后不可恢复。
      </p>
      <template #actions>
        <MButton variant="text" @click="deletingTarget = null">取消</MButton>
        <MButton variant="filled" tone="error" :loading="deletingBusy" @click="confirmDeleteAnnouncement">
          确认删除
        </MButton>
      </template>
    </MDialog>
  </div>
</template>
