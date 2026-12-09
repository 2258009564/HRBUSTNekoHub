<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { apiRequest } from '../api/client'
import {
  MBanner,
  MButton,
  MCard,
  MCheckbox,
  MIconButton,
  MSegmentedButton,
  MSelect,
  MTabs,
  MTextField,
  useSnackbar,
  type MTabItem,
} from '../m3'
import LegalDocDialog, { type LegalDocKind } from '../components/LegalDocDialog.vue'
import { PRIVACY_POLICY_VERSION } from '../data/legal'
import { useAuthStore } from '../stores/auth'
import { useCatalogStore } from '../stores/catalog'
import type { User } from '../types'
import {
  ACADEMIC_GRADES,
  filterMajorsByCollege,
  listColleges,
  studentSelectableMajors,
} from '../utils/catalog'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const catalog = useCatalogStore()
const snackbar = useSnackbar()

const mode = ref<'login' | 'register' | 'reset'>('login')
const loginMethod = ref<'password' | 'code'>('password')
const tabs: MTabItem[] = [
  { value: 'login', label: '登录', icon: 'login' },
  { value: 'register', label: '邮箱注册', icon: 'person_add' },
]
const loginMethodOptions = [
  { value: 'password', label: '密码登录' },
  { value: 'code', label: '验证码登录' },
]

const email = ref('')
const password = ref('')
const confirmPassword = ref('')
const showPassword = ref(false)
const showConfirmPassword = ref(false)
const nickname = ref('')
const code = ref('')
const selectedCollege = ref('')
const majorId = ref<number | null>(null)
const grade = ref<number>(1)
const majorValidationShown = ref(false)
const agreedPrivacy = ref(false)
const legalDialogOpen = ref(false)
const legalDialogKind = ref<LegalDocKind>('privacy')

function openLegalDoc(kind: 'privacy' | 'terms') {
  legalDialogKind.value = kind
  legalDialogOpen.value = true
}

const selectableMajors = computed(() => studentSelectableMajors(catalog.majors))
const colleges = computed(() => listColleges(selectableMajors.value))
const collegeOptions = computed(() => colleges.value.map((college) => ({ value: college, label: college })))
const filteredMajors = computed(() => filterMajorsByCollege(selectableMajors.value, selectedCollege.value))
const majorOptions = computed(() =>
  filteredMajors.value.map((major) => ({
    value: major.id,
    label: major.name,
    hint: selectedCollege.value ? undefined : major.college,
  })),
)

// 切换学院时仅在已选专业不属于新学院时清空，绝不自动选中列表第一个专业
function onCollegeSelected(value: string | number) {
  const nextCollege = String(value || '')
  selectedCollege.value = nextCollege
  if (majorId.value !== null) {
    const current = selectableMajors.value.find((m) => m.id === majorId.value)
    if (!current || (nextCollege && current.college !== nextCollege)) {
      majorId.value = null
    }
  }
}

// 若用户未先选学院而直接搜索选择了专业，同步回填其所在学院
function onMajorSelected(value: string | number) {
  const id = Number(value)
  if (!id) {
    majorId.value = null
    return
  }
  majorId.value = id
  const matched = selectableMajors.value.find((m) => m.id === id)
  if (matched && selectedCollege.value !== matched.college) {
    selectedCollege.value = matched.college
  }
}

const showMajorError = computed(() => majorValidationShown.value && !majorId.value)

onMounted(() => {
  catalog.loadMajors()
})

const loading = ref(false)
const sendingCode = ref(false)
const cooldown = ref(0)
const error = ref('')
const info = ref('')
let timer: number | undefined

onUnmounted(() => {
  if (timer) clearInterval(timer)
})

function switchMode(value: string | number) {
  mode.value = value as 'login' | 'register' | 'reset'
  error.value = ''
  info.value = ''
  password.value = ''
  confirmPassword.value = ''
  code.value = ''
  majorValidationShown.value = false
  if (mode.value === 'register') {
    catalog.loadMajors()
  }
}

watch(loginMethod, () => {
  error.value = ''
  info.value = ''
})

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

async function sendCode(purpose: 'register' | 'login' | 'reset' = 'register') {
  if (!email.value.trim()) {
    error.value = '请先输入邮箱地址'
    return
  }
  sendingCode.value = true
  error.value = ''
  info.value = ''
  const endpoint =
    purpose === 'login'
      ? '/api/auth/login/send-code'
      : purpose === 'reset'
        ? '/api/auth/password/send-reset-code'
        : '/api/auth/send-code'
  try {
    const res = await apiRequest<{ message: string }>(endpoint, {
      method: 'POST',
      body: JSON.stringify({ email: email.value.trim() }),
      skipUnauthorized: true,
    })
    info.value = res.message
    startCooldown()
  } catch (e) {
    error.value = (e as Error).message || '发送验证码失败'
  } finally {
    sendingCode.value = false
  }
}

async function submitLogin() {
  loading.value = true
  error.value = ''
  try {
    const endpoint = loginMethod.value === 'code' ? '/api/auth/login/code' : '/api/auth/login'
    const payload =
      loginMethod.value === 'code'
        ? { email: email.value.trim(), code: code.value.trim() }
        : { email: email.value.trim(), password: password.value }
    const res = await apiRequest<{ token: string; user: User }>(endpoint, {
      method: 'POST',
      body: JSON.stringify(payload),
      skipUnauthorized: true,
    })
    auth.setSession(res.token, res.user)
    snackbar.show(`欢迎回来，${res.user.nickname}`)
    router.push((route.query.redirect as string) || '/')
  } catch (e) {
    error.value = (e as Error).message || '登录失败'
  } finally {
    loading.value = false
  }
}

async function submitRegister() {
  majorValidationShown.value = true
  if (!majorId.value) {
    error.value = '请选择所在学院和所属专业'
    return
  }
  if (password.value !== confirmPassword.value) {
    error.value = '两次输入的密码不一致'
    return
  }
  if (!agreedPrivacy.value) {
    error.value = '请先阅读并同意《隐私协议》与《用户协议》'
    return
  }
  loading.value = true
  error.value = ''
  try {
    const res = await apiRequest<{ token: string; user: User }>('/api/auth/register', {
      method: 'POST',
      body: JSON.stringify({
        email: email.value.trim(),
        code: code.value.trim(),
        password: password.value,
        confirm_password: confirmPassword.value,
        nickname: nickname.value.trim(),
        major_id: majorId.value,
        grade: grade.value,
        agree_privacy: true,
        privacy_version: PRIVACY_POLICY_VERSION,
      }),
      skipUnauthorized: true,
    })
    auth.setSession(res.token, res.user)
    snackbar.show('注册成功，已自动登录')
    router.push((route.query.redirect as string) || '/profile')
  } catch (e) {
    error.value = (e as Error).message || '注册失败'
  } finally {
    loading.value = false
  }
}

async function submitResetPassword() {
  if (password.value.length < 6 || password.value.length > 72) {
    error.value = '新密码长度需在 6 到 72 位之间'
    return
  }
  if (password.value !== confirmPassword.value) {
    error.value = '两次输入的新密码不一致'
    return
  }
  loading.value = true
  error.value = ''
  info.value = ''
  try {
    const res = await apiRequest<{ message: string }>('/api/auth/password/reset', {
      method: 'POST',
      body: JSON.stringify({
        email: email.value.trim(),
        code: code.value.trim(),
        new_password: password.value,
        confirm_password: confirmPassword.value,
      }),
      skipUnauthorized: true,
    })
    snackbar.show(res.message || '密码已重置，请使用新密码登录')
    loginMethod.value = 'password'
    switchMode('login')
  } catch (e) {
    error.value = (e as Error).message || '重置密码失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="flex min-h-[calc(100dvh-9rem)] w-full flex-col items-center justify-center px-4 py-8">
    <MCard
      variant="elevated"
      padding="lg"
      bare-mobile
      :class="['w-full transition-[max-width] spring-spatial-default', mode === 'register' ? 'max-w-lg' : 'max-w-md']"
    >
      <div class="mb-6 text-center">
        <picture class="mx-auto mb-3 block w-fit">
          <source srcset="/hrbustnekohub.webp" type="image/webp" />
          <img
            src="/hrbustnekohub.png"
            alt="HRBUSTNekoHub"
            width="192"
            height="192"
            class="h-14 w-14 rounded-2xl object-contain drop-shadow-sm"
          />
        </picture>
        <h1 id="auth-heading" class="typescale-headline-sm text-on-surface">欢迎使用 HRBUSTNekoHub</h1>
        <p class="mt-1 typescale-body-md text-on-surface-variant">
          登录后即可免费下载全校学习资料
        </p>
      </div>

      <MTabs
        v-if="mode !== 'reset'"
        :model-value="mode"
        :items="tabs"
        class="mb-6"
        @update:model-value="switchMode"
      />

      <form v-if="mode === 'login'" aria-labelledby="auth-heading" class="space-y-4" @submit.prevent="submitLogin">
        <MSegmentedButton
          v-model="loginMethod"
          :items="loginMethodOptions"
          density="compact"
          aria-label="登录方式"
        />

        <MTextField
          v-model="email"
          label="邮箱"
          type="email"
          name="email"
          leading-icon="mail"
          autocomplete="username"
          autocapitalize="none"
          spellcheck="false"
          enterkeyhint="next"
          required
          placeholder="name@qq.com"
        >
          <template v-if="loginMethod === 'code'" #trailing>
            <MButton
              variant="tonal"
              size="s"
              :disabled="sendingCode || cooldown > 0"
              @click="sendCode('login')"
            >
              {{ cooldown > 0 ? `${cooldown}s` : sendingCode ? '发送中' : '发验证码' }}
            </MButton>
          </template>
        </MTextField>

        <template v-if="loginMethod === 'password'">
          <MTextField
            v-model="password"
            label="密码"
            :type="showPassword ? 'text' : 'password'"
            name="password"
            autocomplete="current-password"
            enterkeyhint="done"
            required
          >
            <template #trailing>
              <MIconButton
                :icon="showPassword ? 'visibility_off' : 'visibility'"
                size="s"
                :aria-label="showPassword ? '隐藏密码' : '显示密码'"
                @click="showPassword = !showPassword"
              />
            </template>
          </MTextField>

          <div class="flex justify-end">
            <button
              type="button"
              class="typescale-label-md text-primary hover:underline"
              @click="switchMode('reset')"
            >
              忘记密码？
            </button>
          </div>
        </template>

        <MTextField
          v-else
          v-model="code"
          label="邮箱验证码"
          name="login-code"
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

        <MButton type="submit" variant="filled" block :loading="loading">登录</MButton>
      </form>

      <form v-else-if="mode === 'register'" aria-labelledby="auth-heading" class="space-y-4" @submit.prevent="submitRegister">
        <MTextField
          v-model="email"
          label="邮箱"
          type="email"
          name="email"
          leading-icon="mail"
          autocomplete="username"
          autocapitalize="none"
          spellcheck="false"
          enterkeyhint="next"
          required
          placeholder="name@qq.com"
        >
          <template #trailing>
            <MButton
              variant="tonal"
              size="s"
              :disabled="sendingCode || cooldown > 0"
              @click="sendCode('register')"
            >
              {{ cooldown > 0 ? `${cooldown}s` : sendingCode ? '发送中' : '发验证码' }}
            </MButton>
          </template>
        </MTextField>

        <MTextField
          v-model="code"
          label="邮箱验证码"
          name="one-time-code"
          inputmode="numeric"
          autocomplete="one-time-code"
          autocapitalize="none"
          spellcheck="false"
          enterkeyhint="next"
          required
          :maxlength="6"
          placeholder="6 位数字验证码"
        />

        <MTextField
          v-model="nickname"
          label="展示昵称"
          name="nickname"
          autocomplete="name"
          enterkeyhint="next"
          required
          :minlength="2"
          :maxlength="20"
          placeholder="如：理工某同学（2 到 20 个字符）"
        />

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <MSelect
            :model-value="selectedCollege"
            label="所在学院"
            name="college"
            placeholder="请选择所在学院"
            searchable
            search-placeholder="搜索学院..."
            required
            :options="collegeOptions"
            :empty-text="catalog.majorsLoading ? '加载学院中...' : '暂无学院数据'"
            @update:model-value="onCollegeSelected"
          />
          <MSelect
            :model-value="majorId"
            label="所属专业"
            name="major_id"
            placeholder="请选择所属专业"
            searchable
            search-placeholder="搜索专业名称..."
            required
            :error="showMajorError"
            error-text="请选择你所在的专业"
            :options="majorOptions"
            :empty-text="catalog.majorsLoading ? '加载专业中...' : '暂无专业数据'"
            @update:model-value="onMajorSelected"
          />
        </div>

        <div class="space-y-2">
          <span class="typescale-label-lg text-on-surface">
            当前年级<span class="ml-0.5 text-error" aria-hidden="true">*</span>
          </span>
          <MSegmentedButton
            v-model="grade"
            :items="[...ACADEMIC_GRADES]"
            density="compact"
            aria-label="当前年级"
          />
        </div>

        <MTextField
          v-model="password"
          label="设置密码"
          :type="showPassword ? 'text' : 'password'"
          name="new-password"
          autocomplete="new-password"
          enterkeyhint="next"
          required
          :minlength="6"
          supporting-text="至少 6 位"
        >
          <template #trailing>
            <MIconButton
              :icon="showPassword ? 'visibility_off' : 'visibility'"
              size="s"
              :aria-label="showPassword ? '隐藏密码' : '显示密码'"
              @click="showPassword = !showPassword"
            />
          </template>
        </MTextField>

        <MTextField
          v-model="confirmPassword"
          label="确认密码"
          :type="showConfirmPassword ? 'text' : 'password'"
          name="confirm-password"
          autocomplete="new-password"
          enterkeyhint="done"
          required
          :minlength="6"
          placeholder="请再次输入密码"
        >
          <template #trailing>
            <MIconButton
              :icon="showConfirmPassword ? 'visibility_off' : 'visibility'"
              size="s"
              :aria-label="showConfirmPassword ? '隐藏密码' : '显示密码'"
              @click="showConfirmPassword = !showConfirmPassword"
            />
          </template>
        </MTextField>

        <MBanner v-if="info" tone="success">{{ info }}</MBanner>
        <MBanner v-if="error" tone="error">{{ error }}</MBanner>

        <div class="rounded-xl bg-surface-container-low px-3 py-2.5">
          <MCheckbox v-model="agreedPrivacy">
            <span class="typescale-body-sm text-on-surface-variant">
              我已阅读并同意
              <button
                type="button"
                class="cursor-pointer font-medium text-primary hover:underline"
                @click.stop.prevent="openLegalDoc('privacy')"
              >
                《隐私协议》
              </button>
              与
              <button
                type="button"
                class="cursor-pointer font-medium text-primary hover:underline"
                @click.stop.prevent="openLegalDoc('terms')"
              >
                《用户协议与版权声明》
              </button>
            </span>
          </MCheckbox>
        </div>

        <MButton type="submit" variant="filled" block :loading="loading">完成注册</MButton>
      </form>

      <form v-else aria-labelledby="auth-heading" class="space-y-4" @submit.prevent="submitResetPassword">
        <div class="flex items-center justify-between gap-2">
          <h2 class="typescale-title-md text-on-surface">找回 / 重置密码</h2>
          <span class="sm:hidden">
            <MIconButton
              icon="arrow_back"
              size="s"
              aria-label="返回登录"
              @click="switchMode('login')"
            />
          </span>
          <span class="hidden sm:inline-flex">
            <MButton variant="text" size="s" icon="arrow_back" @click="switchMode('login')">
              返回登录
            </MButton>
          </span>
        </div>

        <MTextField
          v-model="email"
          label="注册邮箱"
          type="email"
          name="email"
          leading-icon="mail"
          autocomplete="username"
          autocapitalize="none"
          spellcheck="false"
          enterkeyhint="next"
          required
          placeholder="name@qq.com"
        >
          <template #trailing>
            <MButton
              variant="tonal"
              size="s"
              :disabled="sendingCode || cooldown > 0"
              @click="sendCode('reset')"
            >
              {{ cooldown > 0 ? `${cooldown}s` : sendingCode ? '发送中' : '发验证码' }}
            </MButton>
          </template>
        </MTextField>

        <MTextField
          v-model="code"
          label="邮箱验证码"
          name="reset-code"
          inputmode="numeric"
          autocomplete="one-time-code"
          autocapitalize="none"
          spellcheck="false"
          enterkeyhint="next"
          required
          :maxlength="6"
          placeholder="6 位数字验证码"
        />

        <MTextField
          v-model="password"
          label="新密码"
          :type="showPassword ? 'text' : 'password'"
          name="new-password"
          autocomplete="new-password"
          enterkeyhint="next"
          required
          :minlength="6"
          supporting-text="至少 6 位"
        >
          <template #trailing>
            <MIconButton
              :icon="showPassword ? 'visibility_off' : 'visibility'"
              size="s"
              :aria-label="showPassword ? '隐藏密码' : '显示密码'"
              @click="showPassword = !showPassword"
            />
          </template>
        </MTextField>

        <MTextField
          v-model="confirmPassword"
          label="确认新密码"
          :type="showConfirmPassword ? 'text' : 'password'"
          name="confirm-new-password"
          autocomplete="new-password"
          enterkeyhint="done"
          required
          :minlength="6"
          placeholder="请再次输入新密码"
        >
          <template #trailing>
            <MIconButton
              :icon="showConfirmPassword ? 'visibility_off' : 'visibility'"
              size="s"
              :aria-label="showConfirmPassword ? '隐藏密码' : '显示密码'"
              @click="showConfirmPassword = !showConfirmPassword"
            />
          </template>
        </MTextField>

        <MBanner v-if="info" tone="success">{{ info }}</MBanner>
        <MBanner v-if="error" tone="error">{{ error }}</MBanner>

        <MButton type="submit" variant="filled" block :loading="loading">确认重置密码</MButton>
      </form>

      <div class="mt-5 flex flex-wrap items-center justify-center gap-x-4 gap-y-2 text-center">
        <RouterLink
          to="/"
          class="typescale-label-lg text-primary hover:underline"
        >
          <span class="hidden sm:inline">返回资料目录</span>
          <span class="sm:hidden">返回</span>
        </RouterLink>
        <button
          type="button"
          class="cursor-pointer typescale-label-md text-on-surface-variant hover:text-primary hover:underline"
          @click="openLegalDoc('privacy')"
        >
          隐私协议
        </button>
        <button
          type="button"
          class="cursor-pointer typescale-label-md text-on-surface-variant hover:text-primary hover:underline"
          @click="openLegalDoc('terms')"
        >
          用户协议
        </button>
        <RouterLink
          to="/profile?tab=about"
          class="typescale-label-md text-on-surface-variant hover:text-primary hover:underline"
        >
          关于与开源许可
        </RouterLink>
      </div>
    </MCard>

    <LegalDocDialog
      v-model:open="legalDialogOpen"
      :kind="legalDialogKind"
    />
  </div>
</template>
