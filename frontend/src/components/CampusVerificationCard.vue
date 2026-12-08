<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { apiRequest } from '../api/client'
import {
  MBanner,
  MButton,
  MCard,
  MEmptyState,
  MTabs,
  MTag,
  MTextField,
  useSnackbar,
} from '../m3'
import { useAuthStore } from '../stores/auth'
import type { User, VerificationMethod, VerificationMethodInfo } from '../types'
import { formatDateTime } from '../utils/format'

const EDU_EMAIL_RE = /^[a-z0-9]{8,16}@stu\.hrbust\.edu\.cn$/

const DEFAULT_METHODS: VerificationMethodInfo[] = [
  {
    method: 'edu_email',
    name: '校内邮箱认证',
    description: '使用 @stu.hrbust.edu.cn 校内邮箱接收 6 位验证码完成自助认证',
    available: true,
  },
  {
    method: 'sso',
    name: '统一身份认证',
    description: '通过学校统一身份认证 / 教务系统授权登录核验在校学号',
    available: false,
    status_hint: '敬请期待',
  },
]

const auth = useAuthStore()
const snackbar = useSnackbar()

const methods = ref<VerificationMethodInfo[]>(DEFAULT_METHODS)
const activeMethod = ref<VerificationMethod>('edu_email')
const eduEmail = ref('')
const code = ref('')
const sendingCode = ref(false)
const verifying = ref(false)
const cooldown = ref(0)
const info = ref('')
const error = ref('')
let timer: number | undefined

const methodTabs = computed(() =>
  methods.value.map((item) => ({
    value: item.method,
    label: item.status_hint ? `${item.name}（${item.status_hint}）` : item.name,
    icon: item.method === 'edu_email' ? 'mail' : 'school',
  })),
)

const currentMethodInfo = computed(() =>
  methods.value.find((item) => item.method === activeMethod.value),
)

function methodLabel(method?: VerificationMethod): string {
  switch (method) {
    case 'edu_email':
      return '校内邮箱认证'
    case 'sso':
      return '统一身份认证'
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
  if (auth.user && !auth.user.is_verified && !auth.user.is_banned) {
    loadMethods()
  }
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>

<template>
  <MCard v-if="auth.user" variant="outlined" padding="lg">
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
      <MTabs
        :model-value="activeMethod"
        :items="methodTabs"
        variant="secondary"
        aria-label="校园身份认证方式"
        @update:model-value="onSwitchMethod"
      />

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

      <MEmptyState
        v-else
        icon="school"
        :title="`${currentMethodInfo?.name || '统一身份认证'}接入中`"
        :description="currentMethodInfo?.description || '后续将支持通过学校统一身份认证 / 教务系统自动核验学号，敬请期待。'"
      />
    </div>
  </MCard>
</template>
