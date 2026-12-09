<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { apiRequest, resolveApiUrl } from '../api/client'
import {
  MAvatar,
  MBanner,
  MButton,
  MCard,
  MIcon,
  MIconButton,
  MLoadingIndicator,
  MStatusPill,
  MTag,
  MTextarea,
  MTooltip,
  useSnackbar,
} from '../m3'
import { useAuthStore } from '../stores/auth'
import type { DynamicCommentItem, DynamicPostItem } from '../types'
import { formatBytes, formatDateTime } from '../utils/format'

const props = withDefaults(
  defineProps<{
    post: DynamicPostItem
    highlighted?: boolean
    defaultExpandComments?: boolean
    clickableAuthor?: boolean
  }>(),
  {
    highlighted: false,
    defaultExpandComments: false,
    clickableAuthor: true,
  },
)

const emit = defineEmits<{
  updated: [post: DynamicPostItem]
  deleted: [id: number]
  share: [post: DynamicPostItem]
  report: [post: DynamicPostItem]
}>()

const router = useRouter()
const auth = useAuthStore()
const snackbar = useSnackbar()

const likeBusy = ref(false)
const commentsOpen = ref(props.defaultExpandComments)
const commentsLoaded = ref(false)
const commentsLoading = ref(false)
const comments = ref<DynamicCommentItem[]>([])
const commentDraft = ref('')
const replyTarget = ref<DynamicCommentItem | null>(null)
const commentSubmitting = ref(false)
const deletingCommentId = ref<number | null>(null)

const isOwnerOrAdmin = computed(
  () => Boolean(auth.user && (auth.user.id === props.post.user_id || auth.isAdmin)),
)
const isActive = computed(() => props.post.status === 'active')

function openAuthorProfile() {
  if (!props.clickableAuthor || !props.post.user_id) return
  router.push(`/users/${props.post.user_id}`)
}

function openMaterialDetail() {
  if (!props.post.material || !props.post.material.available) return
  router.push({ path: '/', query: { material: String(props.post.material.id) } })
}

async function handleToggleLike() {
  if (!isActive.value || likeBusy.value) return
  if (!auth.isLoggedIn) {
    snackbar.show('请先登录后再点赞')
    router.push({ path: '/auth', query: { redirect: router.currentRoute.value.fullPath } })
    return
  }
  likeBusy.value = true
  try {
    const res = await apiRequest<{ liked: boolean; like_count: number }>(
      `/api/dynamics/${props.post.id}/like`,
      { method: 'POST' },
    )
    emit('updated', {
      ...props.post,
      liked_by_me: res.liked,
      like_count: res.like_count,
    })
  } catch (e) {
    snackbar.error((e as Error).message || '点赞操作失败')
  } finally {
    likeBusy.value = false
  }
}

async function loadComments() {
  if (!isActive.value) return
  commentsLoading.value = true
  try {
    const res = await apiRequest<{ items: DynamicCommentItem[] }>(
      `/api/dynamics/${props.post.id}/comments`,
    )
    comments.value = res.items
    commentsLoaded.value = true
  } catch (e) {
    snackbar.error((e as Error).message || '加载动态评论失败')
  } finally {
    commentsLoading.value = false
  }
}

function toggleComments() {
  commentsOpen.value = !commentsOpen.value
  if (commentsOpen.value && !commentsLoaded.value) {
    void loadComments()
  }
}

watch(
  () => props.defaultExpandComments,
  (open) => {
    if (open) {
      commentsOpen.value = true
      if (!commentsLoaded.value) void loadComments()
    }
  },
  { immediate: true },
)

async function submitComment() {
  if (!auth.isLoggedIn) {
    router.push({ path: '/auth', query: { redirect: router.currentRoute.value.fullPath } })
    return
  }
  if (!auth.canUpload) {
    snackbar.error('完成校园认证且账号正常后方可发表评论')
    return
  }
  const text = commentDraft.value.trim()
  if (!text || commentSubmitting.value) return
  commentSubmitting.value = true
  try {
    const res = await apiRequest<{ item: DynamicCommentItem }>(
      `/api/dynamics/${props.post.id}/comments`,
      {
        method: 'POST',
        body: JSON.stringify({
          content: text,
          parent_id: replyTarget.value?.id || undefined,
        }),
      },
    )
    comments.value.push(res.item)
    commentDraft.value = ''
    replyTarget.value = null
    if (res.item.status === 'active') {
      emit('updated', {
        ...props.post,
        comment_count: props.post.comment_count + 1,
      })
      snackbar.show('评论已发送')
    } else {
      snackbar.show('评论已提交，触发内容审核后暂时仅自己可见')
    }
  } catch (e) {
    snackbar.error((e as Error).message || '发送评论失败')
  } finally {
    commentSubmitting.value = false
  }
}

async function deleteComment(cmt: DynamicCommentItem) {
  if (deletingCommentId.value === cmt.id) return
  deletingCommentId.value = cmt.id
  try {
    await apiRequest(`/api/dynamic-comments/${cmt.id}`, { method: 'DELETE' })
    comments.value = comments.value.filter((item) => item.id !== cmt.id)
    if (cmt.status === 'active') {
      emit('updated', {
        ...props.post,
        comment_count: Math.max(0, props.post.comment_count - 1),
      })
    }
    snackbar.show('评论已删除')
  } catch (e) {
    snackbar.error((e as Error).message || '删除评论失败')
  } finally {
    deletingCommentId.value = null
  }
}
</script>

<template>
  <MCard
    :id="`dynamic-${post.id}`"
    :variant="highlighted ? 'elevated' : 'outlined'"
    padding="md"
    :class="[
      'space-y-3 transition-shadow',
      highlighted ? 'ring-2 ring-primary/60' : '',
    ]"
  >
    <!-- 顶部作者与状态栏 -->
    <div class="flex items-start justify-between gap-3">
      <div class="flex min-w-0 items-center gap-2.5">
        <button
          type="button"
          :class="[
            'shrink-0 rounded-full transition-opacity',
            clickableAuthor ? 'cursor-pointer hover:opacity-85' : 'cursor-default',
          ]"
          @click="openAuthorProfile"
        >
          <MAvatar :src="resolveApiUrl(post.user_avatar_url)" :name="post.user_nickname" size="m" />
        </button>

        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-1.5">
            <button
              type="button"
              :class="[
                'truncate typescale-title-sm font-semibold text-on-surface',
                clickableAuthor ? 'cursor-pointer hover:text-primary hover:underline' : 'cursor-default',
              ]"
              @click="openAuthorProfile"
            >
              {{ post.user_nickname }}
            </button>
            <MStatusPill
              icon-only
              :badge="post.user_badge_kind"
              :label="post.user_badge"
              :role="post.user_role"
            />
          </div>
          <p class="typescale-label-sm text-on-surface-variant">
            {{ formatDateTime(post.created_at) }}
            <template v-if="post.major_name"> · {{ post.major_name }}</template>
            <template v-if="post.course_name"> · {{ post.course_name }}</template>
          </p>
        </div>
      </div>

      <div class="flex shrink-0 items-center gap-1">
        <MTooltip v-if="isOwnerOrAdmin" text="删除动态" placement="top">
          <MIconButton
            icon="delete_outline"
            size="xs"
            tone="error"
            aria-label="删除动态"
            @click="emit('deleted', post.id)"
          />
        </MTooltip>
        <MTooltip v-else-if="isActive" text="举报动态" placement="top">
          <MIconButton
            icon="flag"
            size="xs"
            aria-label="举报动态"
            @click="emit('report', post)"
          />
        </MTooltip>
      </div>
    </div>

    <!-- 临时隐藏横幅（仅作者本人或管理员在管理流可见） -->
    <MBanner
      v-if="post.status === 'hidden'"
      tone="warning"
      :title="post.moderation_source === 'admin_manual' ? '当前仅自己可见 · 管理员临时隐藏' : '当前仅自己可见 · 审核中'"
    >
      {{ post.hidden_reason || '该动态当前已暂停对其他用户公开展示，如需恢复可联系管理员或前往账号安全申诉。' }}
    </MBanner>

    <!-- 正文 -->
    <p class="whitespace-pre-wrap break-words typescale-body-lg text-on-surface leading-relaxed">
      {{ post.content }}
    </p>

    <!-- 话题标签 -->
    <div v-if="post.tags && post.tags.length > 0" class="flex flex-wrap gap-1.5">
      <MTag
        v-for="tag in post.tags"
        :key="tag"
        :label="`# ${tag}`"
        tone="secondary"
      />
    </div>

    <!-- 关联资料卡片 -->
    <div
      v-if="post.material && post.material.available"
      class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-outline-variant/60 bg-surface-container-low px-3.5 py-2.5"
    >
      <div class="flex min-w-0 flex-1 items-center gap-2.5">
        <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-primary/12 text-primary">
          <MIcon name="description" :size="20" />
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-1.5">
            <MTag v-if="post.material.is_outdated" label="已过时" tone="warning" icon="history" />
            <p class="truncate typescale-label-lg font-medium text-on-surface">
              {{ post.material.title }}
            </p>
          </div>
          <p class="truncate typescale-label-sm text-on-surface-variant">
            {{ post.material.major_name }} · {{ post.material.course_name }} ·
            {{ post.material.file_ext.toUpperCase() }} · {{ formatBytes(post.material.file_size) }}
          </p>
        </div>
      </div>

      <MButton
        variant="tonal"
        size="xs"
        icon="open_in_new"
        @click="openMaterialDetail"
      >
        查看资料
      </MButton>
    </div>

    <div
      v-else-if="post.material_unavailable"
      class="flex items-center gap-2 rounded-xl border border-outline-variant/40 bg-surface-container-low/60 px-3.5 py-2 typescale-body-sm text-on-surface-variant"
    >
      <MIcon name="info" :size="16" class="shrink-0" />
      <span>关联资料暂不可用（可能已被作者删除或管理员下线）</span>
    </div>

    <!-- 底部互动栏 -->
    <div class="flex flex-wrap items-center justify-between gap-2 border-t border-outline-variant/40 pt-2.5">
      <div class="flex items-center gap-1">
        <MButton
          :variant="post.liked_by_me ? 'tonal' : 'text'"
          size="xs"
          :tone="post.liked_by_me ? 'error' : undefined"
          icon="favorite"
          :loading="likeBusy"
          :disabled="!isActive"
          @click="handleToggleLike"
        >
          {{ post.like_count || 0 }}
        </MButton>

        <MButton
          :variant="commentsOpen ? 'tonal' : 'text'"
          size="xs"
          icon="chat_bubble_outline"
          :disabled="!isActive"
          @click="toggleComments"
        >
          评论 ({{ post.comment_count || 0 }})
        </MButton>

        <MButton
          variant="text"
          size="xs"
          icon="share"
          :disabled="!isActive"
          @click="emit('share', post)"
        >
          分享 ({{ post.share_count || 0 }})
        </MButton>
      </div>
    </div>

    <!-- 评论区 -->
    <div v-if="commentsOpen && isActive" class="space-y-3 rounded-xl bg-surface-container-low/80 p-3.5">
      <div v-if="commentsLoading" class="flex justify-center py-4">
        <MLoadingIndicator :size="28" />
      </div>

      <p v-else-if="comments.length === 0" class="py-1 text-center typescale-body-sm text-on-surface-variant">
        还没有评论，快来抢沙发吧~
      </p>

      <ul v-else class="space-y-2.5">
        <li
          v-for="cmt in comments"
          :key="cmt.id"
          class="rounded-lg bg-surface px-3 py-2 text-sm"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="min-w-0 flex-1 space-y-1">
              <div class="flex flex-wrap items-center gap-1.5">
                <button
                  type="button"
                  class="cursor-pointer typescale-label-md font-medium text-on-surface hover:text-primary hover:underline"
                  @click="router.push(`/users/${cmt.user_id}`)"
                >
                  {{ cmt.user_nickname }}
                </button>
                <MStatusPill
                  icon-only
                  :badge="cmt.user_badge_kind"
                  :label="cmt.user_badge"
                  :role="cmt.user_role"
                />
                <MTag v-if="cmt.is_author" label="作者" tone="primary" />
                <MTag
                  v-if="cmt.status === 'hidden'"
                  :label="cmt.moderation_source === 'admin_manual' ? '仅自己可见 · 管理员隐藏' : '仅自己可见 · 审核中'"
                  tone="warning"
                />
                <span class="typescale-label-sm text-on-surface-variant">
                  {{ formatDateTime(cmt.created_at) }}
                </span>
              </div>

              <p class="whitespace-pre-wrap break-words typescale-body-sm text-on-surface">
                <span v-if="cmt.reply_to_nickname" class="mr-1 font-medium text-primary">
                  回复 @{{ cmt.reply_to_nickname }}：
                </span>
                {{ cmt.content }}
              </p>
            </div>

            <div class="flex shrink-0 items-center gap-0.5">
              <MButton
                variant="text"
                size="xs"
                @click="replyTarget = replyTarget?.id === cmt.id ? null : cmt"
              >
                回复
              </MButton>
              <MIconButton
                v-if="auth.user && (auth.user.id === cmt.user_id || auth.isAdmin)"
                icon="delete_outline"
                size="xs"
                tone="error"
                aria-label="删除动态评论"
                :loading="deletingCommentId === cmt.id"
                @click="deleteComment(cmt)"
              />
            </div>
          </div>
        </li>
      </ul>

      <!-- 回复输入框 -->
      <div v-if="auth.isLoggedIn" class="space-y-2 border-t border-outline-variant/40 pt-2.5">
        <div v-if="replyTarget" class="flex items-center justify-between rounded-lg bg-primary-container/30 px-2.5 py-1 typescale-label-sm text-on-surface">
          <span>正在回复 @{{ replyTarget.user_nickname }}</span>
          <button type="button" class="cursor-pointer text-primary hover:underline" @click="replyTarget = null">
            取消回复
          </button>
        </div>

        <div class="flex flex-col gap-2 sm:flex-row sm:items-end">
          <div class="min-w-0 flex-1">
            <MTextarea
              v-model="commentDraft"
              :rows="2"
              :maxlength="500"
              :placeholder="auth.canUpload ? '写下你的评论或回复...' : '完成校园身份认证后方可发表评论'"
              :disabled="!auth.canUpload"
            />
          </div>
          <MButton
            variant="filled"
            size="s"
            icon="send"
            :loading="commentSubmitting"
            :disabled="!auth.canUpload || !commentDraft.trim()"
            @click="submitComment"
          >
            发送
          </MButton>
        </div>
      </div>
    </div>
  </MCard>
</template>
