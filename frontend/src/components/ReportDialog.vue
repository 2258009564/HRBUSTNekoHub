<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { apiRequest } from '../api/client'
import { MBanner, MButton, MDialog, MRadioGroup, MTextarea } from '../m3'
import type { CommentItem, DynamicPostItem, Material } from '../types'

const props = defineProps<{
  material?: Material | null
  comment?: CommentItem | null
  dynamic?: DynamicPostItem | null
  commentKind?: 'material' | 'dynamic'
}>()

const emit = defineEmits<{ close: []; submitted: [] }>()

const isCommentMode = computed(() => Boolean(props.comment))
const isDynamicMode = computed(() => Boolean(props.dynamic))
const isOpen = computed(() => Boolean(props.material || props.comment || props.dynamic))

const reasonType = ref('mismatch')
const detail = ref('')
const submitting = ref(false)
const error = ref('')

const materialReasons = [
  { value: 'mismatch', label: '内容与标题/专业不符' },
  { value: 'copyright', label: '侵权或未经授权转载' },
  { value: 'spam', label: '广告、引流或垃圾文件' },
  { value: 'illegal', label: '违法违规或不良内容' },
  { value: 'other', label: '其他问题' },
]

const commentReasons = [
  { value: 'abuse', label: '人身攻击、辱骂或不友善言论' },
  { value: 'spam', label: '广告、引流或无意义刷屏' },
  { value: 'illegal', label: '违法违规或不良内容' },
  { value: 'misleading', label: '误导信息或虚假内容' },
  { value: 'other', label: '其他问题' },
]

const reasons = computed(() =>
  isCommentMode.value || isDynamicMode.value ? commentReasons : materialReasons,
)

watch(
  () => [props.material, props.comment, props.dynamic] as const,
  ([material, comment, dynamic]) => {
    if (!material && !comment && !dynamic) return
    reasonType.value = comment || dynamic ? 'abuse' : 'mismatch'
    detail.value = ''
    error.value = ''
  },
)

async function submitReport() {
  if (!props.material && !props.comment && !props.dynamic) return
  submitting.value = true
  error.value = ''
  try {
    const endpoint = props.comment
      ? props.commentKind === 'dynamic'
        ? `/api/dynamic-comments/${props.comment.id}/report`
        : `/api/comments/${props.comment.id}/report`
      : props.dynamic
        ? `/api/dynamics/${props.dynamic.id}/report`
        : `/api/materials/${props.material!.id}/report`
    await apiRequest(endpoint, {
      method: 'POST',
      body: JSON.stringify({ reason_type: reasonType.value, detail: detail.value }),
    })
    emit('submitted')
    emit('close')
  } catch (e) {
    error.value = (e as Error).message || '提交举报失败'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <MDialog
    :open="isOpen"
    :title="isCommentMode ? '举报评论' : isDynamicMode ? '举报动态' : '举报资料'"
    icon="flag"
    @update:open="emit('close')"
  >
    <div class="space-y-4">
      <div v-if="comment" class="rounded-lg bg-surface-container-low p-4">
        <p class="typescale-label-md text-on-surface-variant">@{{ comment.user_nickname }} 的评论</p>
        <p class="mt-1 line-clamp-3 whitespace-pre-wrap break-words typescale-body-md text-on-surface">
          {{ comment.content }}
        </p>
      </div>
      <div v-else-if="dynamic" class="rounded-lg bg-surface-container-low p-4">
        <p class="typescale-label-md text-on-surface-variant">@{{ dynamic.user_nickname }} 的动态</p>
        <p class="mt-1 line-clamp-3 whitespace-pre-wrap break-words typescale-body-md text-on-surface">
          {{ dynamic.content }}
        </p>
      </div>
      <div v-else-if="material" class="rounded-lg bg-surface-container-low p-4">
        <p class="typescale-title-sm text-on-surface">{{ material.title }}</p>
        <p class="mt-1 typescale-body-sm text-on-surface-variant">
          {{ material.major_name }} · {{ material.course_name }}
        </p>
      </div>

      <MRadioGroup v-model="reasonType" name="report-reason" :options="reasons" />

      <MTextarea
        v-model="detail"
        label="补充说明（可选）"
        :rows="3"
        placeholder="请简要说明具体问题，方便管理员核实..."
      />

      <MBanner v-if="error" tone="error">{{ error }}</MBanner>
    </div>

    <template #actions>
      <MButton variant="text" @click="emit('close')">取消</MButton>
      <MButton variant="filled" tone="error" :loading="submitting" @click="submitReport">
        提交举报
      </MButton>
    </template>
  </MDialog>
</template>
