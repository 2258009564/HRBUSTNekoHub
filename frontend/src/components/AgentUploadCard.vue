<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { API_BASE, apiRequest } from '../api/client'
import { MButton, MCard, useSnackbar } from '../m3'
import { useAuthStore } from '../stores/auth'
import { formatDateTime } from '../utils/format'

const endpoint = '/api/auth/agent-upload-key'
const auth = useAuthStore()
const snackbar = useSnackbar()
const token = ref('')
const expiresAt = ref<string | null>(null)
const busy = ref(false)
const error = ref('')

async function updateKey(method: 'GET' | 'POST' | 'DELETE') {
  busy.value = true
  error.value = ''
  try {
    const result = await apiRequest<{ expires_at?: string | null; token?: string }>(endpoint, { method })
    expiresAt.value = result.expires_at ?? null
    token.value = result.token ?? ''
  } catch (cause) {
    error.value = (cause as Error).message
  } finally {
    busy.value = false
  }
}

async function copyToken() {
  try {
    await navigator.clipboard.writeText(token.value)
    snackbar.show('上传密钥已复制')
  } catch {
    snackbar.error('复制失败，请手动选中密钥复制')
  }
}

async function copyPrompt() {
  const origin = window.location.origin
  const apiBase = API_BASE ? new URL(API_BASE, origin).href.replace(/\/$/, '') : origin
  const apiHint = apiBase === origin ? '' : `，站点 API 基地址是 ${apiBase}`
  const prompt = `根据 ${origin}/upload.txt 搜索我的学习资料，按每份资料的内容匹配对应课程，脱敏后逐份上传。上传密钥是 ${token.value}${apiHint}。`
  try {
    await navigator.clipboard.writeText(prompt)
    snackbar.show('Agent 指令已复制')
  } catch {
    snackbar.error('复制失败，请手动复制指南链接和密钥')
  }
}

onMounted(() => updateKey('GET'))
</script>

<template>
  <MCard variant="outlined" padding="lg" bare-mobile>
    <section aria-labelledby="agent-upload-heading" class="space-y-3">
      <h2 id="agent-upload-heading" class="typescale-title-lg text-on-surface">Agent 上传</h2>
      <p class="typescale-body-sm text-on-surface-variant">
        将上传指南和临时密钥交给可信的 Agent，它可以按内容匹配课程，脱敏后逐份发布。密钥有效期为 30 分钟，仅在生成时显示。
      </p>
      <p v-if="!auth.canUpload" class="typescale-body-sm text-on-surface-variant">
        生成密钥需要完成校园身份认证，且账号未被禁言。
      </p>
      <p v-if="expiresAt" class="typescale-body-sm text-on-surface-variant">
        当前密钥到期时间为 {{ formatDateTime(expiresAt) }}。重新生成会使旧密钥失效。
      </p>
      <div v-if="token" class="flex flex-wrap items-center gap-2 rounded-xl bg-surface-container px-3 py-2">
        <code class="min-w-0 break-all text-on-surface">{{ token }}</code>
        <MButton variant="tonal" size="s" icon="content_copy" :disabled="busy" @click="copyToken">
          复制密钥
        </MButton>
        <MButton variant="tonal" size="s" :disabled="busy" @click="copyPrompt">复制 Agent 指令</MButton>
      </div>
      <p v-if="error" role="alert" class="typescale-body-sm text-error">{{ error }}</p>
      <div class="flex flex-wrap gap-2">
        <MButton href="/upload.txt" variant="outlined" size="s">上传指南</MButton>
        <MButton v-if="auth.canUpload" size="s" :disabled="busy" @click="updateKey('POST')">
          {{ expiresAt ? '重新生成密钥' : '生成上传密钥' }}
        </MButton>
        <MButton
          v-if="expiresAt"
          variant="text"
          tone="error"
          size="s"
          :disabled="busy"
          @click="updateKey('DELETE')"
        >
          撤销密钥
        </MButton>
      </div>
    </section>
  </MCard>
</template>
