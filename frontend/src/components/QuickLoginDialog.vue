<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiRequest, resolveApiUrl } from '../api/client'
import { MAvatar, MBanner, MButton, MDialog, MStatusPill, useSnackbar } from '../m3'
import { useAuthStore } from '../stores/auth'
import type { User } from '../types'
import { type BetterHRBUSTMatchedAccount, getQuickLoginToken, requestBridgeRefresh } from '../utils/betterhrbust'

const props = defineProps<{
  open: boolean
  account: BetterHRBUSTMatchedAccount | null
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  dismissed: []
}>()

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()
const snackbar = useSnackbar()

const loading = ref(false)
const error = ref('')

function skipLogin() {
  if (loading.value) return
  error.value = ''
  emit('update:open', false)
  emit('dismissed')
}

function goOtherAccount() {
  if (loading.value) return
  error.value = ''
  emit('update:open', false)
  emit('dismissed')
  router.push({ path: '/auth', query: { redirect: route.fullPath } })
}

async function handleQuickLogin() {
  if (loading.value || !props.account) return
  const clientToken = getQuickLoginToken()
  if (!clientToken) {
    error.value = '未获取到客户端快捷登录凭证，请稍后重试或手动登录'
    return
  }

  loading.value = true
  error.value = ''
  try {
    const res = await apiRequest<{ token: string; user: User }>('/api/auth/betterhrbust/quick-login', {
      method: 'POST',
      body: JSON.stringify({ client_token: clientToken }),
      skipUnauthorized: true,
    })
    auth.setSession(res.token, res.user)
    emit('update:open', false)
    requestBridgeRefresh()
    snackbar.show(`欢迎回来，${res.user.nickname}`)
  } catch (e) {
    error.value = (e as Error).message || '快捷登录失败，请稍后重试'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <MDialog
    :open="open && !!account"
    size="sm"
    icon="verified_user"
    title="检测到已绑定账号"
    :dismissible="!loading"
    :show-close="!loading"
    @update:open="!$event && skipLogin()"
  >
    <div v-if="account" class="space-y-4">
      <p class="typescale-body-sm text-on-surface-variant">
        你在 BetterHRBUST 当前登录的学号已绑定下方 NekoHub 账号，可一键快捷登录；也可选择暂不登录直接浏览资料。
      </p>

      <div class="flex items-center gap-3 rounded-2xl border border-outline-variant/60 bg-surface-container-low p-3.5">
        <MAvatar
          :src="resolveApiUrl(account.avatar_url)"
          :name="account.nickname"
          size="m"
        />
        <div class="min-w-0 flex-1 space-y-1">
          <div class="flex flex-wrap items-center gap-1.5">
            <span class="truncate typescale-title-sm font-semibold text-on-surface">
              {{ account.nickname }}
            </span>
            <MStatusPill
              :badge="account.badge"
              :label="account.badge_label"
            />
          </div>
          <p v-if="account.email_masked" class="truncate typescale-body-xs text-on-surface-variant">
            {{ account.email_masked }}
          </p>
        </div>
      </div>

      <MBanner v-if="account.is_banned" tone="warning" title="账号状态提示">
        该账号当前处于禁言状态，登录后仍可正常浏览与下载资料，暂无法上传或评论。
      </MBanner>

      <MBanner v-if="error" tone="error">{{ error }}</MBanner>
    </div>

    <template #actions>
      <div class="flex w-full flex-wrap items-center justify-between gap-2">
        <MButton
          variant="text"
          size="s"
          tone="neutral"
          :disabled="loading"
          @click="goOtherAccount"
        >
          其他账号
        </MButton>
        <div class="flex items-center gap-2">
          <MButton
            variant="outlined"
            size="s"
            :disabled="loading"
            @click="skipLogin"
          >
            暂不登录
          </MButton>
          <MButton
            variant="filled"
            size="s"
            icon="login"
            :loading="loading"
            @click="handleQuickLogin"
          >
            快捷登录
          </MButton>
        </div>
      </div>
    </template>
  </MDialog>
</template>
