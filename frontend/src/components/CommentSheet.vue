<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiRequest, resolveApiUrl } from '../api/client'
import {
  MAvatar,
  MBanner,
  MButton,
  MIcon,
  MIconButton,
  MProgressCircular,
  MSegmentedButton,
  MSideSheet,
  MStatusPill,
  MTag,
  MTextarea,
  useSnackbar,
} from '../m3'
import { useAuthStore } from '../stores/auth'
import type { CommentItem, Material } from '../types'
import { formatDateTime } from '../utils/format'

const props = defineProps<{
  open: boolean
  material: Material | null
  highlightCommentId?: number | null
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  commentCountChanged: [materialId: number, delta: number]
  shareComment: [comment: CommentItem]
}>()

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()
const snackbar = useSnackbar()

const sort = ref<'hot' | 'latest'>('hot')
const comments = ref<CommentItem[]>([])
const total = ref(0)
const loading = ref(false)
const error = ref('')

const replyTarget = ref<{ rootId: number; parentId: number; nickname: string } | null>(null)
const draft = ref('')
const submitting = ref(false)

const expandedReplies = ref<Record<number, CommentItem[]>>({})
const loadingReplies = ref<Record<number, boolean>>({})

const sortOptions = [
  { value: 'hot', label: '按热度' },
  { value: 'latest', label: '按最新' },
]

const sheetTitle = computed(() =>
  props.material ? `评论区 (${props.material.comment_count})` : '评论区',
)

async function loadComments() {
  if (!props.material) return
  loading.value = true
  error.value = ''
  try {
    const res = await apiRequest<{ items: CommentItem[]; total: number }>(
      `/api/materials/${props.material.id}/comments?sort=${sort.value}&page=1&page_size=50`,
    )
    comments.value = res.items
    total.value = res.total
    expandedReplies.value = {}
  } catch (e) {
    error.value = (e as Error).message || '加载评论失败'
  } finally {
    loading.value = false
  }
}

watch(
  () => [props.open, props.material?.id, sort.value],
  () => {
    if (props.open && props.material) {
      replyTarget.value = null
      loadComments()
    }
  },
)

function requireLogin(): boolean {
  if (auth.isLoggedIn) return true
  snackbar.show('登录后即可参与评论互动')
  emit('update:open', false)
  router.push({ path: '/auth', query: { redirect: route.fullPath } })
  return false
}

function startReply(rootId: number, target: CommentItem) {
  if (!requireLogin()) return
  replyTarget.value = {
    rootId,
    parentId: target.id,
    nickname: target.user_nickname,
  }
}

async function submitComment() {
  if (!props.material || !requireLogin()) return
  const content = draft.value.trim()
  if (!content) return
  submitting.value = true
  try {
    const res = await apiRequest<{ item: CommentItem }>(
      `/api/materials/${props.material.id}/comments`,
      {
        method: 'POST',
        body: JSON.stringify({
          content,
          parent_id: replyTarget.value?.parentId,
        }),
      },
    )
    const created = res.item
    if (!replyTarget.value) {
      comments.value.unshift(created)
      total.value += 1
    } else {
      const root = comments.value.find((c) => c.id === replyTarget.value!.rootId)
      if (root) {
        root.reply_count += 1
        if (expandedReplies.value[root.id]) {
          expandedReplies.value[root.id]!.push(created)
        } else {
          root.preview_replies = [...(root.preview_replies || []), created]
        }
      }
    }
    emit('commentCountChanged', props.material.id, 1)
    draft.value = ''
    replyTarget.value = null
    snackbar.show('评论已发布')
  } catch (e) {
    snackbar.error((e as Error).message || '发表评论失败')
  } finally {
    submitting.value = false
  }
}

async function loadAllReplies(root: CommentItem) {
  loadingReplies.value[root.id] = true
  try {
    const res = await apiRequest<{ items: CommentItem[] }>(
      `/api/comments/${root.id}/replies?page=1&page_size=50`,
    )
    expandedReplies.value[root.id] = res.items
  } catch (e) {
    snackbar.error((e as Error).message || '加载回复失败')
  } finally {
    loadingReplies.value[root.id] = false
  }
}

async function toggleLike(item: CommentItem) {
  if (!requireLogin()) return
  try {
    const res = await apiRequest<{ liked: boolean; like_count: number }>(
      `/api/comments/${item.id}/like`,
      { method: 'POST' },
    )
    item.liked_by_me = res.liked
    item.like_count = res.like_count
  } catch (e) {
    snackbar.error((e as Error).message || '点赞失败')
  }
}

async function toggleFavorite(item: CommentItem) {
  if (!requireLogin()) return
  try {
    const res = await apiRequest<{ favorited: boolean; favorite_count: number }>(
      `/api/comments/${item.id}/favorite`,
      { method: 'POST' },
    )
    item.favorited_by_me = res.favorited
    item.favorite_count = res.favorite_count
    snackbar.show(res.favorited ? '已收藏该评论' : '已取消收藏评论')
  } catch (e) {
    snackbar.error((e as Error).message || '收藏失败')
  }
}

function canDelete(item: CommentItem): boolean {
  return !!auth.user && (auth.user.id === item.user_id || auth.isAdmin)
}

async function deleteComment(item: CommentItem, root?: CommentItem) {
  try {
    await apiRequest(`/api/comments/${item.id}`, { method: 'DELETE' })
    if (!root) {
      const removedCount = 1 + item.reply_count
      comments.value = comments.value.filter((c) => c.id !== item.id)
      total.value = Math.max(0, total.value - 1)
      if (props.material) emit('commentCountChanged', props.material.id, -removedCount)
    } else {
      root.reply_count = Math.max(0, root.reply_count - 1)
      if (expandedReplies.value[root.id]) {
        expandedReplies.value[root.id] = expandedReplies.value[root.id]!.filter((r) => r.id !== item.id)
      }
      if (root.preview_replies) {
        root.preview_replies = root.preview_replies.filter((r) => r.id !== item.id)
      }
      if (props.material) emit('commentCountChanged', props.material.id, -1)
    }
    snackbar.show('评论已删除')
  } catch (e) {
    snackbar.error((e as Error).message || '删除失败')
  }
}

function visibleReplies(root: CommentItem): CommentItem[] {
  return expandedReplies.value[root.id] ?? root.preview_replies ?? []
}
</script>

<template>
  <MSideSheet
    :open="open"
    :title="sheetTitle"
    show-close
    aria-label="资料评论区"
    @update:open="emit('update:open', $event)"
  >
    <div v-if="material" class="flex h-full flex-col gap-4">
      <div class="flex flex-wrap items-center justify-between gap-2 border-b border-outline-variant pb-3">
        <p class="min-w-0 flex-1 truncate typescale-body-md font-medium text-on-surface">
          {{ material.title }}
        </p>
        <MSegmentedButton
          class="w-full sm:w-auto shrink-0"
          :model-value="sort"
          :items="sortOptions"
          density="compact"
          @update:model-value="sort = $event as 'hot' | 'latest'"
        />
      </div>

      <div class="min-h-0 flex-1 space-y-4 overflow-y-auto overscroll-contain pr-1">
        <div v-if="loading" class="flex justify-center py-10">
          <MProgressCircular indeterminate />
        </div>

        <MBanner v-else-if="error" tone="error" title="加载失败">
          {{ error }}
        </MBanner>

        <div
          v-else-if="comments.length === 0"
          class="flex flex-col items-center justify-center py-12 text-center text-on-surface-variant"
        >
          <MIcon name="chat_bubble_outline" :size="36" class="mb-2 opacity-60" />
          <p class="typescale-title-sm text-on-surface">还没有人评论</p>
          <p class="mt-1 typescale-body-sm">快来抢沙发，分享这份资料的使用感受或勘误吧</p>
        </div>

        <div
          v-for="item in comments"
          :key="item.id"
          :class="[
            'rounded-xl border p-3.5 transition-colors',
            highlightCommentId === item.id
              ? 'border-primary bg-primary-container/20'
              : 'border-outline-variant bg-surface-container-lowest',
          ]"
        >
          <div class="flex items-start gap-2.5">
            <MAvatar :src="resolveApiUrl(item.user_avatar_url)" :name="item.user_nickname" size="s" />
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="typescale-label-lg text-on-surface">{{ item.user_nickname }}</span>
                <MTag v-if="item.is_uploader" label="作者" tone="primary" />
                <MStatusPill :badge="item.user_badge_kind" :label="item.user_badge" :role="item.user_role" />
              </div>
              <p class="mt-1.5 whitespace-pre-wrap break-words typescale-body-md text-on-surface">
                {{ item.content }}
              </p>

              <div class="mt-2 flex flex-wrap items-center justify-between gap-2 text-on-surface-variant">
                <span class="typescale-label-sm">{{ formatDateTime(item.created_at) }}</span>
                <div class="flex flex-wrap items-center gap-1">
                  <MButton
                    variant="text"
                    size="xs"
                    :icon="item.liked_by_me ? 'favorite' : 'favorite_border'"
                    :class="item.liked_by_me ? 'text-error' : ''"
                    @click="toggleLike(item)"
                  >
                    {{ item.like_count || '赞' }}
                  </MButton>
                  <MButton variant="text" size="xs" icon="reply" @click="startReply(item.id, item)">
                    回复
                  </MButton>
                  <MIconButton
                    :icon="item.favorited_by_me ? 'bookmark' : 'bookmark_border'"
                    size="s"
                    :aria-label="item.favorited_by_me ? '取消收藏评论' : '收藏评论'"
                    :class="item.favorited_by_me ? 'text-primary' : ''"
                    @click="toggleFavorite(item)"
                  />
                  <MIconButton
                    icon="share"
                    size="s"
                    aria-label="分享评论"
                    @click="emit('shareComment', item)"
                  />
                  <MIconButton
                    v-if="canDelete(item)"
                    icon="delete_outline"
                    size="s"
                    aria-label="删除评论"
                    @click="deleteComment(item)"
                  />
                </div>
              </div>

              <!-- 楼中楼回复 -->
              <div
                v-if="visibleReplies(item).length > 0"
                class="mt-3 space-y-2.5 rounded-lg bg-surface-container-low p-3"
              >
                <div
                  v-for="reply in visibleReplies(item)"
                  :key="reply.id"
                  :class="[
                    'rounded-md p-1.5',
                    highlightCommentId === reply.id ? 'bg-primary-container/30' : '',
                  ]"
                >
                  <div class="flex flex-wrap items-center gap-1.5 typescale-label-md">
                    <MAvatar
                      v-if="reply.user_avatar_url"
                      :src="resolveApiUrl(reply.user_avatar_url)"
                      :name="reply.user_nickname"
                      size="s"
                      class="!h-5 !w-5 !typescale-label-sm"
                    />
                    <span class="text-on-surface">{{ reply.user_nickname }}</span>
                    <MTag v-if="reply.is_uploader" label="作者" tone="primary" />
                    <MStatusPill v-if="reply.user_role === 'admin'" :role="reply.user_role" />
                    <template v-if="reply.reply_to_nickname">
                      <span class="text-on-surface-variant">回复</span>
                      <span class="text-primary">@{{ reply.reply_to_nickname }}</span>
                    </template>
                  </div>
                  <p class="mt-1 whitespace-pre-wrap break-words typescale-body-sm text-on-surface">
                    {{ reply.content }}
                  </p>
                  <div class="mt-1 flex flex-wrap items-center justify-between gap-1 text-on-surface-variant">
                    <span class="typescale-label-sm">{{ formatDateTime(reply.created_at) }}</span>
                    <div class="flex flex-wrap items-center gap-0.5">
                      <MButton
                        variant="text"
                        size="xs"
                        :icon="reply.liked_by_me ? 'favorite' : 'favorite_border'"
                        :class="reply.liked_by_me ? 'text-error' : ''"
                        @click="toggleLike(reply)"
                      >
                        {{ reply.like_count || '赞' }}
                      </MButton>
                      <MButton variant="text" size="xs" @click="startReply(item.id, reply)">
                        回复
                      </MButton>
                      <MIconButton
                        :icon="reply.favorited_by_me ? 'bookmark' : 'bookmark_border'"
                        size="s"
                        aria-label="收藏回复"
                        :class="reply.favorited_by_me ? 'text-primary' : ''"
                        @click="toggleFavorite(reply)"
                      />
                      <MIconButton
                        icon="share"
                        size="s"
                        aria-label="分享回复"
                        @click="emit('shareComment', reply)"
                      />
                      <MIconButton
                        v-if="canDelete(reply)"
                        icon="delete_outline"
                        size="s"
                        aria-label="删除回复"
                        @click="deleteComment(reply, item)"
                      />
                    </div>
                  </div>
                </div>

                <MButton
                  v-if="!expandedReplies[item.id] && item.reply_count > visibleReplies(item).length"
                  variant="text"
                  size="xs"
                  :loading="loadingReplies[item.id]"
                  @click="loadAllReplies(item)"
                >
                  展开其余 {{ item.reply_count - visibleReplies(item).length }} 条回复
                </MButton>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 底部输入区 -->
      <div class="border-t border-outline-variant pt-3 space-y-2">
        <div
          v-if="replyTarget"
          class="flex items-center justify-between rounded-lg bg-surface-container px-3 py-1.5 typescale-label-md text-on-surface-variant"
        >
          <span>正在回复 <strong class="text-primary">@{{ replyTarget.nickname }}</strong></span>
          <MButton variant="text" size="xs" @click="replyTarget = null">取消</MButton>
        </div>

        <div class="flex items-end gap-2">
          <MTextarea
            v-model="draft"
            class="min-w-0 flex-1"
            :rows="2"
            :placeholder="auth.isLoggedIn ? (replyTarget ? `回复 @${replyTarget.nickname}...` : '发一条友善的评论吧...') : '登录后即可发表评论...'"
            @keydown.ctrl.enter.prevent="submitComment"
          />
          <MButton
            variant="filled"
            icon="send"
            :loading="submitting"
            :disabled="!draft.trim()"
            @click="submitComment"
          >
            发送
          </MButton>
        </div>
      </div>
    </div>
  </MSideSheet>
</template>
