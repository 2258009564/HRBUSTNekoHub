<script setup lang="ts">
import { computed, ref } from 'vue'
import { onBeforeRouteLeave, useRouter } from 'vue-router'
import { apiRequest } from '../api/client'
import {
  MBanner,
  MButton,
  MCard,
  MChip,
  MDialog,
  MIcon,
  MLoadingIndicator,
  MTextField,
  useDebouncedFn,
  useSnackbar,
} from '../m3'
import { useAuthStore } from '../stores/auth'
import type { DynamicPostItem, Material, MaterialPage } from '../types'
import { DYNAMIC_TAGS } from '../utils/format'

const MAX_LENGTH = 800

const router = useRouter()
const auth = useAuthStore()
const snackbar = useSnackbar()

const content = ref('')
const formTags = ref<string[]>([])
const submitting = ref(false)
const submitted = ref(false)
const formError = ref('')

// 关联资料搜索
const materialQuery = ref('')
const materialCandidates = ref<Material[]>([])
const materialSearching = ref(false)
const selectedMaterial = ref<Material | null>(null)

// 离开草稿确认弹窗
const leaveConfirmOpen = ref(false)
const allowLeaveOnce = ref(false)
let pendingNextRoute: string | null = null

const charCount = computed(() => content.value.length)
const trimmedLength = computed(() => content.value.trim().length)
const progressPercent = computed(() => Math.min(100, Math.round((charCount.value / MAX_LENGTH) * 100)))
const isNearLimit = computed(() => charCount.value >= MAX_LENGTH - 80)
const isOverLimit = computed(() => charCount.value > MAX_LENGTH)

const hasUnsavedDraft = computed(
  () =>
    !submitted.value &&
    (trimmedLength.value > 0 ||
      formTags.value.length > 0 ||
      Boolean(selectedMaterial.value)),
)

const debouncedMaterialSearch = useDebouncedFn(async () => {
  const q = materialQuery.value.trim()
  if (!q) {
    materialCandidates.value = []
    return
  }
  materialSearching.value = true
  try {
    const res = await apiRequest<MaterialPage>(
      `/api/materials?q=${encodeURIComponent(q)}&page=1&page_size=6`,
    )
    materialCandidates.value = res.items
  } catch {
    materialCandidates.value = []
  } finally {
    materialSearching.value = false
  }
}, 280)

function onMaterialQueryInput(val: string) {
  materialQuery.value = val
  debouncedMaterialSearch.run()
}

function toggleFormTag(tag: string) {
  if (formTags.value.includes(tag)) {
    formTags.value = formTags.value.filter((t) => t !== tag)
  } else if (formTags.value.length < 5) {
    formTags.value = [...formTags.value, tag]
  } else {
    snackbar.show('每条动态最多选择 5 个标签')
  }
}

function handleCancel() {
  if (window.history.state?.back === '/dynamics') {
    router.back()
  } else {
    router.push('/dynamics')
  }
}

function confirmLeave() {
  leaveConfirmOpen.value = false
  allowLeaveOnce.value = true
  const target = pendingNextRoute || '/dynamics'
  pendingNextRoute = null
  router.push(target)
}

onBeforeRouteLeave((to) => {
  if (allowLeaveOnce.value || !hasUnsavedDraft.value) {
    return true
  }
  pendingNextRoute = to.fullPath
  leaveConfirmOpen.value = true
  return false
})

async function submitDynamic() {
  if (!auth.canUpload) {
    snackbar.error('完成校园认证且账号正常后方可发布校园动态')
    return
  }
  const text = content.value.trim()
  if (!text) {
    formError.value = '请输入动态正文内容'
    return
  }
  if (text.length > MAX_LENGTH) {
    formError.value = `动态正文不能超过 ${MAX_LENGTH} 字`
    return
  }

  submitting.value = true
  formError.value = ''
  try {
    const res = await apiRequest<{ item: DynamicPostItem }>('/api/dynamics', {
      method: 'POST',
      body: JSON.stringify({
        content: text,
        material_id: selectedMaterial.value?.id || undefined,
        tags: formTags.value,
      }),
    })
    submitted.value = true
    allowLeaveOnce.value = true
    if (res.item.status === 'active') {
      snackbar.show('校园动态已发布')
      router.replace('/dynamics')
    } else {
      snackbar.show('动态已发布，审核通过前暂仅自己可见（可在个人空间「我的动态」查看）')
      router.replace({ path: '/space', query: { tab: 'dynamics' } })
    }
  } catch (e) {
    formError.value = (e as Error).message || '发布动态失败'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="mx-auto max-w-6xl px-4 py-6 sm:px-6">
    <MBanner v-if="!auth.canUpload" tone="warning" title="暂不可发布动态" class="mb-5">
      完成校园身份认证且账号状态正常后，即可发布纯文字校园动态。
    </MBanner>

    <div class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
      <!-- 左侧：大尺寸纯文字编辑器 -->
      <MCard variant="outlined" padding="lg" bare-mobile class="flex flex-col space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 class="typescale-title-lg font-medium text-on-surface">撰写校园动态</h2>
            <p class="mt-0.5 typescale-body-sm text-on-surface-variant">
              纯文字发布，支持课程心得、复习情报、寻资料求助与勘误提醒（不支持图片）
            </p>
          </div>
          <span
            :class="[
              'rounded-full px-3 py-1 typescale-label-md tabular-nums font-medium',
              isOverLimit
                ? 'bg-error-container text-on-error-container'
                : isNearLimit
                  ? 'bg-tertiary-container text-on-tertiary-container'
                  : 'bg-surface-container-high text-on-surface-variant',
            ]"
          >
            {{ charCount }} / {{ MAX_LENGTH }} 字
          </span>
        </div>

        <div class="relative flex-1">
          <textarea
            v-model="content"
            :maxlength="MAX_LENGTH"
            :disabled="!auth.canUpload || submitting"
            placeholder="写下你的想法：例如某门课程的重点章节、老师考核方式、考前复习建议，或附带一份站内资料链接帮助同学..."
            class="min-h-[280px] w-full resize-y rounded-2xl border border-outline-variant bg-surface-container-lowest p-4 typescale-body-lg leading-relaxed text-on-surface outline-none transition-colors placeholder:text-on-surface-variant/65 focus:border-primary focus:ring-2 focus:ring-primary/15 disabled:cursor-not-allowed disabled:opacity-60 sm:min-h-[340px] sm:p-5"
          />
        </div>

        <!-- 字数进度条 -->
        <div class="space-y-1.5">
          <div class="h-1.5 w-full overflow-hidden rounded-full bg-surface-container-highest">
            <div
              :class="[
                'h-full rounded-full transition-all duration-200',
                isOverLimit ? 'bg-error' : isNearLimit ? 'bg-tertiary' : 'bg-primary',
              ]"
              :style="{ width: `${progressPercent}%` }"
            />
          </div>
          <div class="flex items-center justify-between typescale-label-sm text-on-surface-variant">
            <span>仅限纯文字，最多 {{ MAX_LENGTH }} 字</span>
            <span v-if="isNearLimit">还可输入 {{ Math.max(0, MAX_LENGTH - charCount) }} 字</span>
          </div>
        </div>

        <MBanner v-if="formError" tone="error">{{ formError }}</MBanner>

        <div class="flex flex-wrap items-center justify-end gap-2.5 border-t border-outline-variant/40 pt-4">
          <MButton variant="text" :disabled="submitting" @click="handleCancel">
            取消
          </MButton>
          <MButton
            variant="filled"
            icon="send"
            :loading="submitting"
            :disabled="!auth.canUpload || !trimmedLength || isOverLimit"
            @click="submitDynamic"
          >
            发布动态
          </MButton>
        </div>
      </MCard>

      <!-- 右侧：标签与资料关联 -->
      <aside class="space-y-4">
        <MCard variant="outlined" padding="md" class="space-y-3">
          <div class="flex items-center justify-between">
            <h3 class="typescale-title-sm font-medium text-on-surface">话题标签</h3>
            <span class="typescale-label-sm text-on-surface-variant">最多 5 个</span>
          </div>
          <div class="flex flex-wrap gap-1.5">
            <MChip
              v-for="tag in DYNAMIC_TAGS"
              :key="tag"
              variant="filter"
              :label="tag"
              :selected="formTags.includes(tag)"
              @update:selected="toggleFormTag(tag)"
            />
          </div>
        </MCard>

        <MCard variant="outlined" padding="md" class="space-y-3">
          <div class="flex items-center justify-between gap-2">
            <h3 class="typescale-title-sm font-medium text-on-surface">附带站内资料（可选）</h3>
            <MButton
              v-if="selectedMaterial"
              variant="text"
              size="xs"
              tone="error"
              icon="close"
              @click="selectedMaterial = null"
            >
              移除
            </MButton>
          </div>

          <div
            v-if="selectedMaterial"
            class="flex items-center gap-2.5 rounded-xl border border-primary/40 bg-primary-container/20 px-3 py-2.5"
          >
            <MIcon name="description" :size="20" class="shrink-0 text-primary" />
            <div class="min-w-0 flex-1">
              <p class="truncate typescale-label-lg font-medium text-on-surface">
                {{ selectedMaterial.title }}
              </p>
              <p class="truncate typescale-label-sm text-on-surface-variant">
                {{ selectedMaterial.major_name }} · {{ selectedMaterial.course_name }}
              </p>
            </div>
          </div>

          <template v-else>
            <MTextField
              :model-value="materialQuery"
              leading-icon="search"
              placeholder="搜索资料标题或课程名..."
              @update:model-value="onMaterialQueryInput"
            />
            <div v-if="materialSearching" class="flex justify-center py-2">
              <MLoadingIndicator :size="24" />
            </div>
            <ul
              v-else-if="materialCandidates.length > 0"
              class="max-h-52 space-y-1 overflow-y-auto pt-1"
            >
              <li
                v-for="mat in materialCandidates"
                :key="mat.id"
                class="flex cursor-pointer items-center justify-between gap-2 rounded-xl px-2.5 py-2 transition-colors hover:bg-surface-container"
                @click="selectedMaterial = mat; materialCandidates = []; materialQuery = ''"
              >
                <div class="min-w-0 flex-1">
                  <p class="truncate typescale-body-sm font-medium text-on-surface">{{ mat.title }}</p>
                  <p class="truncate typescale-label-sm text-on-surface-variant">
                    {{ mat.major_name }} · {{ mat.course_name }} · {{ mat.file_ext.toUpperCase() }}
                  </p>
                </div>
                <MButton variant="text" size="xs" icon="add">选择</MButton>
              </li>
            </ul>
          </template>
        </MCard>
      </aside>
    </div>

    <MDialog
      v-model:open="leaveConfirmOpen"
      title="放弃当前动态草稿？"
      icon="warning"
      size="sm"
    >
      <p class="typescale-body-md text-on-surface-variant">
        你还有未发布的动态内容，离开当前页面后将不会保存。
      </p>
      <template #actions>
        <MButton variant="text" @click="leaveConfirmOpen = false">继续编辑</MButton>
        <MButton variant="filled" tone="error" @click="confirmLeave">放弃离开</MButton>
      </template>
    </MDialog>
  </div>
</template>
