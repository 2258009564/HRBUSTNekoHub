<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { apiRequest } from '../api/client'
import {
  MBanner,
  MButton,
  MCard,
  MIconButton,
  MSegmentedButton,
  MSelect,
  MTabs,
  MTextField,
  useSnackbar,
} from '../m3'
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

const mode = ref<'login' | 'register'>('login')
const tabs = [
  { value: 'login', label: '登录', icon: 'login' },
  { value: 'register', label: '邮箱注册', icon: 'person_add' },
]

const email = ref('')
const password = ref('')
const showPassword = ref(false)
const nickname = ref('')
const code = ref('')
const selectedCollege = ref('')
const majorId = ref<number>(0)
const grade = ref<number>(1)

const selectableMajors = computed(() => studentSelectableMajors(catalog.majors))
const colleges = computed(() => listColleges(selectableMajors.value))
const collegeOptions = computed(() => colleges.value.map((college) => ({ value: college, label: college })))
const filteredMajors = computed(() => filterMajorsByCollege(selectableMajors.value, selectedCollege.value))
const majorOptions = computed(() =>
  filteredMajors.value.map((major) => ({ value: major.id, label: major.name })),
)

watch(
  selectableMajors,
  (list) => {
    if (list.length === 0) return
    if (!selectedCollege.value || !colleges.value.includes(selectedCollege.value)) {
      selectedCollege.value = list[0]!.college
    }
    if (!majorId.value || !filteredMajors.value.some((m) => m.id === majorId.value)) {
      majorId.value = filteredMajors.value[0]?.id ?? 0
    }
  },
  { immediate: true },
)

watch(selectedCollege, () => {
  const first = filteredMajors.value[0]
  if (first && !filteredMajors.value.some((major) => major.id === majorId.value)) {
    majorId.value = first.id
  }
})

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
  mode.value = value as 'login' | 'register'
  error.value = ''
  info.value = ''
  if (mode.value === 'register') {
    catalog.loadMajors()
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

async function sendCode() {
  if (!email.value.trim()) {
    error.value = '请先输入邮箱地址'
    return
  }
  sendingCode.value = true
  error.value = ''
  info.value = ''
  try {
    const res = await apiRequest<{ message: string }>('/api/auth/send-code', {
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
    const res = await apiRequest<{ token: string; user: User }>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email: email.value.trim(), password: password.value }),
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
  if (!majorId.value) {
    error.value = '请选择所在学院和专业'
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
        nickname: nickname.value.trim(),
        major_id: majorId.value,
        grade: grade.value,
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
</script>

<template>
  <div class="flex min-h-[calc(100dvh-9rem)] w-full flex-col items-center justify-center px-4 py-8">
    <MCard
      variant="elevated"
      padding="lg"
      :class="['w-full transition-[max-width] spring-spatial-default', mode === 'register' ? 'max-w-lg' : 'max-w-md']"
    >
      <div class="mb-6 text-center">
        <img
          src="/hrbustnekohub.png"
          alt="HRBUSTNekoHub"
          class="mx-auto mb-3 h-14 w-14 rounded-2xl object-cover shadow-sm"
        />
        <h1 id="auth-heading" class="typescale-headline-sm text-on-surface">欢迎使用 HRBUSTNekoHub</h1>
        <p class="mt-1 typescale-body-md text-on-surface-variant">
          登录后即可免费下载全校学习资料
        </p>
      </div>

      <MTabs :model-value="mode" :items="tabs" class="mb-6" @update:model-value="switchMode" />

      <form v-if="mode === 'login'" aria-labelledby="auth-heading" class="space-y-4" @submit.prevent="submitLogin">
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
        />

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

        <MBanner v-if="error" tone="error">{{ error }}</MBanner>

        <MButton type="submit" variant="filled" block :loading="loading">登录</MButton>
      </form>

      <form v-else aria-labelledby="auth-heading" class="space-y-4" @submit.prevent="submitRegister">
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
              @click="sendCode"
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
          placeholder="如：理工某同学（资料卡片上展示）"
        />

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <MSelect
            v-model="selectedCollege"
            label="所在学院"
            name="college"
            required
            :options="collegeOptions"
            :empty-text="catalog.majorsLoading ? '加载学院中...' : '暂无学院数据'"
          />
          <MSelect
            v-model="majorId"
            label="所属专业"
            name="major_id"
            required
            :options="majorOptions"
            :empty-text="catalog.majorsLoading ? '加载专业中...' : '暂无专业数据'"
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
          enterkeyhint="done"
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

        <MBanner v-if="info" tone="success">{{ info }}</MBanner>
        <MBanner v-if="error" tone="error">{{ error }}</MBanner>

        <MButton type="submit" variant="filled" block :loading="loading">完成注册</MButton>
      </form>

      <div class="mt-5 text-center">
        <RouterLink
          to="/"
          class="typescale-label-lg text-primary hover:underline"
        >
          返回资料目录
        </RouterLink>
      </div>
    </MCard>
  </div>
</template>
