<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { apiRequest } from '../api/client'
import { MBanner, MButton, MCard, MIconButton, MTextField } from '../m3'
import { useAdminAuthStore } from '../stores/auth'
import type { User } from '../types'

const router = useRouter()
const auth = useAdminAuthStore()

const email = ref('')
const password = ref('')
const showPassword = ref(false)
const loading = ref(false)
const error = ref('')

async function submitLogin() {
  loading.value = true
  error.value = ''
  try {
    const res = await apiRequest<{ token: string; user: User }>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email: email.value.trim(), password: password.value }),
      skipUnauthorized: true,
    })
    if (res.user.role !== 'admin') {
      error.value = '该账号不是管理员，无法登录管理后台'
      return
    }
    auth.setSession(res.token, res.user)
    router.push({ name: 'dashboard' })
  } catch (e) {
    error.value = (e as Error).message || '登录失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="flex min-h-dvh items-center justify-center bg-surface px-4 py-12">
    <MCard variant="elevated" padding="lg" class="w-full max-w-md">
      <div class="mb-6 flex items-center gap-3">
        <picture class="shrink-0">
          <source srcset="/hrbustnekohub.webp" type="image/webp" />
          <img
            src="/hrbustnekohub.png"
            alt="HRBUSTNekoHub Admin"
            width="192"
            height="192"
            class="h-12 w-12 shrink-0 rounded-xl object-contain"
          />
        </picture>
        <div>
          <h1 class="typescale-headline-sm text-on-surface">管理员登录</h1>
          <p class="typescale-body-sm text-on-surface-variant">仅限 HRBUSTNekoHub 管理员账号访问</p>
        </div>
      </div>

      <form class="space-y-4" @submit.prevent="submitLogin">
        <MTextField
          v-model="email"
          label="管理员邮箱"
          type="email"
          name="email"
          leading-icon="mail"
          autocomplete="username"
          enterkeyhint="next"
          required
          placeholder="admin@hrbust-nekohub.local"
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

        <MButton type="submit" variant="filled" block :loading="loading">进入管理后台</MButton>
      </form>
    </MCard>
  </div>
</template>
