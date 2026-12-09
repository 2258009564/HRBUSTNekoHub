<script setup lang="ts">
import { computed, ref } from 'vue'
import { apiRequest } from '../api/client'
import { MButton, MDialog, MTextField, useSnackbar } from '../m3'

const props = defineProps<{
  open: boolean
  title: string
  subtitle?: string
  url: string
  shareApiPath?: string
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  shared: [shareCount: number]
}>()

const snackbar = useSnackbar()
const sharing = ref(false)

const shareCopyText = computed(() => {
  const detail = props.subtitle ? `（${props.subtitle}）` : ''
  return `【HRBUSTNekoHub 学习资料分享】${props.title}${detail}\n直达链接：${props.url}`
})

const canNativeShare = computed(() => typeof navigator !== 'undefined' && typeof navigator.share === 'function')

async function recordShare() {
  if (!props.shareApiPath || sharing.value) return
  sharing.value = true
  try {
    const res = await apiRequest<{ share_count: number }>(props.shareApiPath, { method: 'POST' })
    emit('shared', res.share_count)
  } catch {
    // 分享计数失败不阻断用户复制
  } finally {
    sharing.value = false
  }
}

async function copyText(text: string, label: string) {
  try {
    await navigator.clipboard.writeText(text)
    snackbar.show(`${label}已复制到剪贴板`)
    await recordShare()
  } catch {
    snackbar.error('复制失败，请手动选中复制')
  }
}

async function nativeShare() {
  if (!canNativeShare.value) return
  try {
    await navigator.share({
      title: props.title,
      text: shareCopyText.value,
      url: props.url,
    })
    await recordShare()
  } catch {
    // 用户取消系统分享
  }
}
</script>

<template>
  <MDialog :open="open" title="分享给同学" icon="share" @update:open="emit('update:open', $event)">
    <div class="space-y-4">
      <div class="rounded-xl bg-surface-container-low p-3.5">
        <p class="typescale-title-sm text-on-surface">{{ title }}</p>
        <p v-if="subtitle" class="mt-1 typescale-body-sm text-on-surface-variant">{{ subtitle }}</p>
      </div>

      <MTextField
        :model-value="url"
        label="直达链接"
        readonly
      />

      <div class="flex flex-wrap gap-2">
        <MButton
          variant="filled"
          icon="content_copy"
          @click="copyText(shareCopyText, '分享口令')"
        >
          复制分享口令
        </MButton>
        <MButton
          variant="tonal"
          icon="link"
          @click="copyText(url, '直达链接')"
        >
          仅复制链接
        </MButton>
        <MButton
          v-if="canNativeShare"
          variant="outlined"
          icon="ios_share"
          @click="nativeShare"
        >
          系统分享
        </MButton>
      </div>
    </div>

    <template #actions>
      <MButton variant="text" @click="emit('update:open', false)">完成</MButton>
    </template>
  </MDialog>
</template>
