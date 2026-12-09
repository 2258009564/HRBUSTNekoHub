<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiRequest } from '../api/client'
import {
  MBanner,
  MButton,
  MCard,
  MEmptyState,
  MIcon,
  MTag,
  MTextField,
  useSnackbar,
  type IconName,
} from '../m3'
import { useAuthStore } from '../stores/auth'
import type { User, VerificationMethod, VerificationMethodInfo } from '../types'
import { isBetterHRBUSTClient } from '../utils/betterhrbust'
import { formatDateTime } from '../utils/format'

const EDU_EMAIL_RE = /^[a-z0-9]{8,16}@stu\.hrbust\.edu\.cn$/
const SSO_STATE_STORAGE_KEY = 'nekohub_sso_state'
const SSO_CHANNEL_NAME = 'nekohub_sso_verify'

const DEFAULT_METHODS: VerificationMethodInfo[] = [
  {
    method: 'edu_email',
    name: '校内邮箱认证',
    description: '使用 @stu.hrbust.edu.cn 校内邮箱接收 6 位验证码完成自助认证',
    available: true,
  },
  {
    method: 'sso',
    name: 'BetterHRBUST验证',
    description: '通过 BetterHRBUST 桌面端实时授权登录核验在校学号',
    available: false,
    status_hint: '敬请期待',
  },
]

const auth = useAuthStore()
const snackbar = useSnackbar()
const route = useRoute()
const router = useRouter()

const methods = ref<VerificationMethodInfo[]>(DEFAULT_METHODS)
const activeMethod = ref<VerificationMethod>('edu_email')
const eduEmail = ref('')
const code = ref('')
const sendingCode = ref(false)
const verifying = ref(false)
const cooldown = ref(0)
const info = ref('')
const error = ref('')
const inBetterHRBUSTClient = ref(isBetterHRBUSTClient())
let timer: number | undefined
let ssoChannel: BroadcastChannel | undefined

function handleBridgeReady() {
  inBetterHRBUSTClient.value = isBetterHRBUSTClient()
}

const methodTabs = computed<
  Array<{
    value: VerificationMethod
    label: string
    icon?: IconName
    iconUrl?: string
  }>
>(() =>
  methods.value.map((item) => {
    const displayName = item.method === 'sso' ? 'BetterHRBUST验证' : item.name
    return {
      value: item.method,
      label: item.status_hint ? `${displayName}（${item.status_hint}）` : displayName,
      icon: item.method === 'edu_email' ? 'mail' : undefined,
      iconUrl: item.method === 'sso' ? '/BetterHRBUST.png' : undefined,
    }
  }),
)

const currentMethodInfo = computed(() =>
  methods.value.find((item) => item.method === activeMethod.value),
)

function methodLabel(method?: VerificationMethod): string {
  switch (method) {
    case 'edu_email':
      return '校内邮箱认证'
    case 'sso':
      return 'BetterHRBUST验证'
    case 'manual':
      return '管理员核验'
    default:
      return '校园身份认证'
  }
}

function startCooldown() {
  cooldown.value = 60
  if (timer) clearInterval(timer)
  timer = window.setInterval(() => {
    cooldown.value -= 1
    if (cooldown.value <= 0) {
      clearInterval(timer)
      timer = undefined
    }
  }, 1000)
}

function onSwitchMethod(val: string | number) {
  activeMethod.value = val as VerificationMethod
  error.value = ''
  info.value = ''
}

async function loadMethods() {
  try {
    const res = await apiRequest<{ items: VerificationMethodInfo[] }>('/api/auth/verification/methods')
    if (Array.isArray(res.items) && res.items.length > 0) {
      methods.value = res.items
      if (!methods.value.some((item) => item.method === activeMethod.value)) {
        activeMethod.value = methods.value[0]!.method
      }
    }
  } catch {
    // 接口不可用时回退内置渠道描述，保证页面正常展示
  }
}

async function sendCode() {
  const normalized = eduEmail.value.trim().toLowerCase()
  if (!EDU_EMAIL_RE.test(normalized)) {
    error.value = '请输入 <学号>@stu.hrbust.edu.cn 格式的校内邮箱（学号为 8~16 位数字或字母）'
    return
  }
  sendingCode.value = true
  error.value = ''
  info.value = ''
  try {
    const res = await apiRequest<{ message: string }>('/api/auth/verification/edu/send-code', {
      method: 'POST',
      body: JSON.stringify({ edu_email: normalized }),
    })
    eduEmail.value = normalized
    info.value = res.message || '验证码已发送至你的校内邮箱，10 分钟内有效'
    startCooldown()
  } catch (e) {
    error.value = (e as Error).message || '发送验证码失败'
  } finally {
    sendingCode.value = false
  }
}

async function submitVerify() {
  const normalized = eduEmail.value.trim().toLowerCase()
  if (!EDU_EMAIL_RE.test(normalized)) {
    error.value = '请输入 <学号>@stu.hrbust.edu.cn 格式的校内邮箱（学号为 8~16 位数字或字母）'
    return
  }
  const trimmedCode = code.value.trim()
  if (!/^\d{6}$/.test(trimmedCode)) {
    error.value = '请输入 6 位数字验证码'
    return
  }

  verifying.value = true
  error.value = ''
  try {
    const res = await apiRequest<{ message: string; user: User }>('/api/auth/verification/verify', {
      method: 'POST',
      body: JSON.stringify({
        method: 'edu_email',
        edu_email: normalized,
        code: trimmedCode,
      }),
    })
    auth.setUser(res.user)
    code.value = ''
    info.value = ''
    snackbar.show(res.message || '校园身份认证成功，已解锁上传权限')
  } catch (e) {
    error.value = (e as Error).message || '认证核验失败'
  } finally {
    verifying.value = false
  }
}

onMounted(() => {
  window.addEventListener('betterhrbust:bridge-ready', handleBridgeReady)
  handleBridgeReady()
  if (typeof BroadcastChannel !== 'undefined') {
    ssoChannel = new BroadcastChannel(SSO_CHANNEL_NAME)
    ssoChannel.onmessage = (ev) => {
      if (ev.data?.type === 'verified' && ev.data?.user) {
        auth.setUser(ev.data.user as User)
        snackbar.show('已完成 BetterHRBUST 桌面端校园身份认证')
      }
    }
  }
  if (auth.user && !auth.user.is_verified && !auth.user.is_banned) {
    loadMethods()
  }
})

onUnmounted(() => {
  window.removeEventListener('betterhrbust:bridge-ready', handleBridgeReady)
  if (timer) clearInterval(timer)
  ssoChannel?.close()
})

function generateSSOState(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return Math.random().toString(36).slice(2) + Date.now().toString(36)
}

function launchDesktopSSO() {
  error.value = ''
  info.value = ''
  const state = generateSSOState()
  try {
    localStorage.setItem(
      SSO_STATE_STORAGE_KEY,
      JSON.stringify({ state, expiresAt: Date.now() + 5 * 60 * 1000 }),
    )
  } catch {
    // 忽略存储受限异常
  }
  const redirectUri = `${window.location.origin}/#/profile?tab=verify`
  const params = new URLSearchParams({
    client_id: 'hrbust-nekohub',
    redirect_uri: redirectUri,
    scope: 'student_id,college,major',
    state,
  })
  info.value = '正在唤起 BetterHRBUST 桌面端，请在桌面端确认授权…'
  window.location.href = `betterhrbust://oauth/authorize?${params.toString()}`
}

function validateAndConsumeSSOState(incomingState: string): boolean {
  try {
    const raw = localStorage.getItem(SSO_STATE_STORAGE_KEY)
    if (!raw) return true
    localStorage.removeItem(SSO_STATE_STORAGE_KEY)
    const parsed = JSON.parse(raw) as { state?: string; expiresAt?: number }
    if (parsed.expiresAt && parsed.expiresAt < Date.now()) {
      return false
    }
    if (parsed.state && incomingState && parsed.state !== incomingState) {
      return false
    }
    return true
  } catch {
    return true
  }
}

async function submitSSOToken(rawToken: string) {
  const token = rawToken.trim()
  if (!token) {
    error.value = '请先粘贴 BetterHRBUST 授权凭证'
    return
  }
  verifying.value = true
  error.value = ''
  info.value = ''
  try {
    const res = await apiRequest<{ message: string; user: User }>('/api/auth/verification/verify', {
      method: 'POST',
      body: JSON.stringify({
        method: 'sso',
        sso_token: token,
      }),
    })
    auth.setUser(res.user)
    snackbar.show(res.message || '校园身份认证成功，已解锁上传权限')
    ssoChannel?.postMessage({ type: 'verified', user: res.user })
  } catch (e) {
    error.value = (e as Error).message || 'BetterHRBUST 授权凭证核验失败'
  } finally {
    verifying.value = false
  }
}

watch(
  () => route.query.sso_token,
  async (val) => {
    const token = typeof val === 'string' ? val.trim() : ''
    if (!token || !auth.user || auth.user.is_verified || auth.user.is_banned) return
    activeMethod.value = 'sso'
    const incomingState = typeof route.query.state === 'string' ? route.query.state : ''
    const nextQuery = { ...route.query }
    delete nextQuery.sso_token
    delete nextQuery.state
    await router.replace({ query: nextQuery })
    if (!validateAndConsumeSSOState(incomingState)) {
      error.value = '授权状态校验失败或已过期，请重新点击唤起 BetterHRBUST 桌面端'
      return
    }
    await submitSSOToken(token)
  },
  { immediate: true },
)
</script>

<template>
  <MCard v-if="auth.user" variant="outlined" padding="lg" bare-mobile>
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div class="space-y-1">
        <div class="flex flex-wrap items-center gap-2">
          <h2 id="campus-verify-heading" class="typescale-title-lg text-on-surface">校园身份认证</h2>
          <MTag
            v-if="auth.user.is_verified"
            tone="success"
            icon="verified"
            :label="methodLabel(auth.user.verification_method)"
          />
          <MTag
            v-if="auth.user.is_verified && auth.user.student_id_bound"
            tone="primary"
            icon="shield"
            label="已绑定学号摘要"
          />
        </div>
        <p class="typescale-body-sm text-on-surface-variant">
          所有认证方式均统一提取学号并以 HMAC-SHA256 不可逆加盐哈希防重绑定，数据库不保存明文学号与校内邮箱。
        </p>
      </div>
    </div>

    <div v-if="auth.user.is_verified" class="mt-4">
      <MBanner tone="success" icon="verified" title="已完成校园身份认证">
        <p>
          当前账号已通过「{{ methodLabel(auth.user.verification_method) }}」完成核验{{
            auth.user.verified_at ? `（认证时间：${formatDateTime(auth.user.verified_at)}）` : ''
          }}，已具备上传分享资料及共建专业/课程权限。
        </p>
      </MBanner>
    </div>

    <div v-else-if="auth.user.is_banned" class="mt-4">
      <MBanner tone="error" title="暂无法进行校园身份认证">
        当前账号处于禁言状态，无法发起校园身份自助认证。
      </MBanner>
    </div>

    <div v-else class="mt-5 space-y-4">
      <div
        role="tablist"
        aria-label="校园身份认证方式"
        class="flex flex-wrap gap-2"
      >
        <button
          v-for="tab in methodTabs"
          :key="tab.value"
          type="button"
          role="tab"
          :aria-selected="activeMethod === tab.value"
          :class="[
            'inline-flex w-full cursor-pointer items-center justify-center gap-2 rounded-full px-4 py-2.5 typescale-label-lg transition-colors spring-effects-fast sm:w-auto',
            activeMethod === tab.value
              ? 'bg-secondary-container font-medium text-on-secondary-container'
              : 'border border-outline-variant/60 bg-surface-container-low text-on-surface-variant hover:bg-on-surface/8 hover:text-on-surface',
          ]"
          @click="onSwitchMethod(tab.value)"
        >
          <img
            v-if="tab.iconUrl"
            :src="tab.iconUrl"
            alt=""
            aria-hidden="true"
            class="h-4.5 w-4.5 shrink-0 rounded-sm object-contain"
          />
          <MIcon
            v-else-if="tab.icon"
            :name="tab.icon"
            :size="18"
            :filled="activeMethod === tab.value"
            class="shrink-0"
          />
          <span class="truncate">{{ tab.label }}</span>
        </button>
      </div>

      <form
        v-if="activeMethod === 'edu_email'"
        aria-labelledby="campus-verify-heading"
        class="space-y-4"
        @submit.prevent="submitVerify"
      >
        <MTextField
          v-model="eduEmail"
          label="哈尔滨理工大学校内邮箱"
          type="email"
          name="edu_email"
          leading-icon="mail"
          autocapitalize="none"
          spellcheck="false"
          enterkeyhint="next"
          required
          placeholder="2023010101@stu.hrbust.edu.cn"
          supporting-text="仅放行 <学号>@stu.hrbust.edu.cn 格式（学号为 8~16 位数字或字母），同一学号仅限绑定一个账号"
        >
          <template #trailing>
            <MButton
              variant="tonal"
              size="s"
              :disabled="sendingCode || cooldown > 0"
              @click="sendCode"
            >
              {{ cooldown > 0 ? `${cooldown}s` : sendingCode ? '发送中' : '发验证码' }}
            </MButton>
          </template>
        </MTextField>

        <MTextField
          v-model="code"
          label="校内邮箱验证码"
          name="edu_verify_code"
          inputmode="numeric"
          autocomplete="one-time-code"
          autocapitalize="none"
          spellcheck="false"
          enterkeyhint="done"
          required
          :maxlength="6"
          placeholder="6 位数字验证码"
        />

        <MBanner v-if="info" tone="success">{{ info }}</MBanner>
        <MBanner v-if="error" tone="error">{{ error }}</MBanner>

        <div class="flex justify-end">
          <MButton type="submit" variant="filled" icon="verified" :loading="verifying">
            提交校园认证
          </MButton>
        </div>
      </form>

      <div v-else-if="currentMethodInfo?.available" class="space-y-4">
        <div class="flex items-start gap-3 rounded-xl bg-surface-container-low p-3.5 sm:items-center">
          <img
            src="/BetterHRBUST.png"
            alt="BetterHRBUST"
            class="h-10 w-10 shrink-0 rounded-xl object-contain"
          />
          <div class="min-w-0 flex-1">
            <div class="typescale-title-sm text-on-surface">BetterHRBUST 一键学生身份认证</div>
            <p class="mt-0.5 typescale-body-sm text-on-surface-variant">
              点击下方按钮将自动唤起本机已登录教务系统的 BetterHRBUST 客户端，实时校验在线会话，仅向本站提供经过签名的非敏感学号摘要，绝不传输教务密码与 Cookie。
            </p>
          </div>
        </div>

        <MBanner v-if="!inBetterHRBUSTClient" tone="info" title="使用前请先安装客户端">
          <span class="hidden lg:inline">请先安装 1.9.0 桌面客户端（macOS、iOS 暂不支持）。</span>
          <span class="lg:hidden">请先安装 1.9.0 Android 客户端（macOS、iOS 暂不支持）。</span>
        </MBanner>

        <MBanner v-if="info" tone="success">{{ info }}</MBanner>
        <MBanner v-if="error" tone="error">{{ error }}</MBanner>

        <div
          :class="[
            'flex flex-col gap-2.5 sm:flex-row sm:flex-wrap sm:items-center',
            inBetterHRBUSTClient ? 'sm:justify-end' : 'sm:justify-between',
          ]"
        >
          <div v-if="!inBetterHRBUSTClient" class="flex flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-center">
            <MButton
              variant="outlined"
              size="s"
              icon="open_in_new"
              class="w-full sm:w-auto"
              href="https://betterhrbust.kamisato.top"
              target="_blank"
              rel="noopener noreferrer"
            >
              前往介绍页
            </MButton>
            <MButton
              variant="tonal"
              size="s"
              icon="download"
              class="w-full sm:w-auto"
              href="https://github.com/Glassous/BetterHRBUST/releases"
              target="_blank"
              rel="noopener noreferrer"
            >
              下载客户端（Releases）
            </MButton>
          </div>

          <MButton
            variant="filled"
            size="s"
            icon="open_in_new"
            class="w-full sm:w-auto"
            :loading="verifying"
            @click="launchDesktopSSO"
          >
            <template v-if="inBetterHRBUSTClient">认证</template>
            <template v-else>
              <span class="hidden lg:inline">启动 BetterHRBUST 桌面端完成认证</span>
              <span class="hidden sm:inline lg:hidden">启动 BetterHRBUST 客户端完成认证</span>
              <span class="sm:hidden">启动 BetterHRBUST 认证</span>
            </template>
          </MButton>
        </div>
      </div>

      <MEmptyState
        v-else
        icon="school"
        :title="`${currentMethodInfo?.name || 'BetterHRBUST验证'}接入中`"
        :description="currentMethodInfo?.description || '后续将支持通过 BetterHRBUST 桌面端自动核验学号，敬请期待。'"
      />
    </div>
  </MCard>
</template>
