<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { apiRequest, resolveApiUrl } from '../api/client'
import {
  MAvatar,
  MBanner,
  MButton,
  MDialog,
  MLoadingIndicator,
  MStatusPill,
  MSwitch,
  MTag,
  MTextarea,
  useSnackbar,
} from '../m3'
import type { Material, OutdatedFeedbackItem } from '../types'
import { formatDateTime } from '../utils/format'

const props = withDefaults(
  defineProps<{
    material: Material | null
    mode?: 'manage' | 'feedback'
  }>(),
  { mode: 'feedback' },
)

const emit = defineEmits<{
  close: []
  updated: [payload: Partial<Material> & { id: number }]
}>()

const snackbar = useSnackbar()

const draftOutdated = ref(false)
const reason = ref('')
const saving = ref(false)
const error = ref('')

const feedbacks = ref<OutdatedFeedbackItem[]>([])
const feedbacksLoading = ref(false)
const dismissing = ref(false)

const isManage = computed(() => props.mode === 'manage')
const pendingFeedbacks = computed(() => feedbacks.value.filter((item) => item.status === 'pending'))

watch(
  () => [props.material, props.mode] as const,
  async ([material, mode]) => {
    error.value = ''
    feedbacks.value = []
    if (!material) return
    if (mode === 'manage') {
      draftOutdated.value = Boolean(material.is_outdated)
      reason.value = material.outdated_reason || ''
      await loadFeedbacks(material.id)
    } else {
      reason.value = ''
    }
  },
)

async function loadFeedbacks(materialId: number) {
  feedbacksLoading.value = true
  try {
    const res = await apiRequest<{ items: OutdatedFeedbackItem[] }>(
      `/api/materials/${materialId}/outdated-feedbacks`,
    )
    feedbacks.value = res.items
  } catch {
    feedbacks.value = []
  } finally {
    feedbacksLoading.value = false
  }
}

async function handleSaveOutdated() {
  if (!props.material || saving.value) return
  saving.value = true
  error.value = ''
  try {
    const res = await apiRequest<{ message: string; item: Material }>(
      `/api/materials/${props.material.id}/outdated`,
      {
        method: 'PATCH',
        body: JSON.stringify({
          is_outdated: draftOutdated.value,
          reason: draftOutdated.value ? reason.value.trim() : '',
        }),
      },
    )
    snackbar.show(res.message)
    emit('updated', res.item)
    emit('close')
  } catch (e) {
    error.value = (e as Error).message || '更新资料过时状态失败'
  } finally {
    saving.value = false
  }
}

async function handleDismissFeedbacks() {
  if (!props.material || dismissing.value) return
  dismissing.value = true
  error.value = ''
  try {
    const res = await apiRequest<{ message: string }>(
      `/api/materials/${props.material.id}/outdated-feedbacks/dismiss`,
      { method: 'POST' },
    )
    snackbar.show(res.message || '已忽略当前过时反馈')
    feedbacks.value = feedbacks.value.map((f) =>
      f.status === 'pending' ? { ...f, status: 'dismissed' } : f,
    )
    emit('updated', {
      id: props.material.id,
      outdated_feedback_count: 0,
    })
  } catch (e) {
    error.value = (e as Error).message || '忽略反馈失败'
  } finally {
    dismissing.value = false
  }
}

async function handleSubmitFeedback() {
  if (!props.material || saving.value) return
  saving.value = true
  error.value = ''
  try {
    const res = await apiRequest<{ message: string; outdated_feedback_count: number }>(
      `/api/materials/${props.material.id}/outdated-feedback`,
      {
        method: 'POST',
        body: JSON.stringify({ reason: reason.value.trim() }),
      },
    )
    snackbar.show(res.message)
    emit('updated', {
      id: props.material.id,
      outdated_feedback_count: res.outdated_feedback_count,
      outdated_feedback_by_me: true,
    })
    emit('close')
  } catch (e) {
    error.value = (e as Error).message || '提交反馈失败'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <MDialog
    :open="Boolean(material)"
    size="sm"
    :title="isManage ? '资料时效与过时标记' : '反馈资料可能已过时'"
    icon="history"
    @update:open="emit('close')"
  >
    <div v-if="material" class="space-y-4">
      <div class="rounded-lg bg-surface-container-low p-3.5">
        <div class="flex flex-wrap items-center gap-1.5">
          <MTag v-if="material.is_outdated" label="已过时" tone="warning" icon="history" />
          <p class="min-w-0 flex-1 truncate typescale-title-sm text-on-surface">
            {{ material.title }}
          </p>
        </div>
        <p class="mt-1 typescale-body-sm text-on-surface-variant">
          {{ material.major_name }} · {{ material.course_name }}
        </p>
      </div>

      <template v-if="isManage">
        <div class="flex items-center justify-between gap-3 rounded-xl border border-outline-variant/60 px-4 py-3">
          <div class="space-y-0.5">
            <p class="typescale-label-lg font-medium text-on-surface">标记为「已过时」</p>
            <p class="typescale-body-sm text-on-surface-variant">
              标记后仍保留在线预览与下载权限，仅在页面提示读者注意新版差异。
            </p>
          </div>
          <MSwitch v-model="draftOutdated" label="" />
        </div>

        <MTextarea
          v-if="draftOutdated"
          v-model="reason"
          label="过时说明（可选，将展示给查看资料的同学）"
          :rows="3"
          :maxlength="300"
          placeholder="例如：2026 年新版课程大纲已调整第 4 章，部分题型仅作参考。"
        />

        <!-- 用户过时反馈列表 -->
        <div class="space-y-2 border-t border-outline-variant/40 pt-3">
          <div class="flex items-center justify-between gap-2">
            <span class="typescale-label-md font-medium text-on-surface">
              用户过时反馈（待处理 {{ pendingFeedbacks.length }}）
            </span>
            <MButton
              v-if="pendingFeedbacks.length > 0"
              variant="text"
              size="xs"
              icon="done_all"
              :loading="dismissing"
              @click="handleDismissFeedbacks"
            >
              忽略当前反馈
            </MButton>
          </div>

          <div v-if="feedbacksLoading" class="flex justify-center py-4">
            <MLoadingIndicator :size="28" />
          </div>

          <p
            v-else-if="feedbacks.length === 0"
            class="rounded-lg bg-surface-container-low/70 px-3 py-2.5 typescale-body-sm text-on-surface-variant"
          >
            暂无其他用户提交过时反馈。
          </p>

          <ul v-else class="max-h-48 space-y-2 overflow-y-auto pr-1">
            <li
              v-for="fb in feedbacks"
              :key="fb.id"
              class="rounded-lg bg-surface-container-low p-2.5 text-sm"
            >
              <div class="flex items-center justify-between gap-2">
                <div class="flex min-w-0 items-center gap-1.5">
                  <MAvatar :src="resolveApiUrl(fb.user_avatar_url)" :name="fb.user_nickname" size="s" />
                  <span class="truncate typescale-label-md text-on-surface">{{ fb.user_nickname }}</span>
                  <MStatusPill
                    icon-only
                    :badge="fb.user_badge_kind"
                    :label="fb.user_badge"
                    :role="fb.user_role"
                  />
                </div>
                <MTag
                  :label="fb.status === 'pending' ? '待核实' : fb.status === 'accepted' ? '已采纳' : '已忽略'"
                  :tone="fb.status === 'pending' ? 'warning' : fb.status === 'accepted' ? 'success' : 'neutral'"
                />
              </div>
              <p class="mt-1.5 whitespace-pre-wrap break-words typescale-body-sm text-on-surface-variant">
                {{ fb.reason || '反馈该资料内容可能已过时' }}
              </p>
              <p class="mt-1 typescale-label-sm text-on-surface-variant/75">
                {{ formatDateTime(fb.created_at) }}
              </p>
            </li>
          </ul>
        </div>
      </template>

      <template v-else>
        <MBanner v-if="material.is_outdated" tone="warning" title="该资料已标记为「已过时」">
          {{ material.outdated_reason || '上传者或管理员已提示该资料存在版本差异，但仍支持在线预览与下载。' }}
        </MBanner>

        <MBanner v-else-if="material.outdated_feedback_by_me" tone="info" title="你已提交过反馈">
          感谢你的反馈！已记录并通知上传者及管理员核实。
        </MBanner>

        <template v-else>
          <p class="typescale-body-sm text-on-surface-variant">
            发现教材改版、授课大纲更新或往年试卷题型已过期？提交反馈可提醒上传者与管理员更新标注（不会影响现有下载与预览）。
          </p>
          <MTextarea
            v-model="reason"
            label="补充说明（可选）"
            :rows="3"
            :maxlength="300"
            placeholder="例如：教材已改版为第五版，部分公式与章节编号不一致..."
          />
        </template>
      </template>

      <MBanner v-if="error" tone="error">{{ error }}</MBanner>
    </div>

    <template #actions>
      <MButton variant="text" :disabled="saving" @click="emit('close')">
        关闭
      </MButton>
      <MButton
        v-if="isManage"
        variant="filled"
        icon="save"
        :loading="saving"
        @click="handleSaveOutdated"
      >
        保存状态
      </MButton>
      <MButton
        v-else-if="material && !material.outdated_feedback_by_me"
        variant="filled"
        icon="history"
        :loading="saving"
        @click="handleSubmitFeedback"
      >
        提交过时反馈
      </MButton>
    </template>
  </MDialog>
</template>
