<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  PRIVACY_POLICY_SECTIONS,
  PRIVACY_POLICY_UPDATED_AT,
  PRIVACY_POLICY_VERSION,
  TERMS_OF_SERVICE_SECTIONS,
} from '../data/legal'
import { MBanner, MButton, MDialog, MTabs, MTag, useSnackbar, type MTabItem } from '../m3'
import { useAuthStore } from '../stores/auth'

defineProps<{
  open: boolean
}>()

const auth = useAuthStore()
const router = useRouter()
const snackbar = useSnackbar()

const activeDoc = ref<'privacy' | 'terms'>('privacy')
const submitting = ref(false)
const error = ref('')

const docTabs: MTabItem[] = [
  { value: 'privacy', label: '隐私协议', icon: 'shield' },
  { value: 'terms', label: '用户协议与版权声明', icon: 'description' },
]

const requiredVersion = computed(
  () => auth.user?.privacy_policy_required_version || PRIVACY_POLICY_VERSION,
)
const isUpdate = computed(() => Boolean(auth.user?.privacy_policy_version))

async function handleAgree() {
  submitting.value = true
  error.value = ''
  try {
    await auth.agreePrivacy(requiredVersion.value)
    snackbar.show('已同意最新隐私协议，祝你使用愉快')
  } catch (e) {
    error.value = (e as Error).message || '提交同意状态失败，请稍后重试'
  } finally {
    submitting.value = false
  }
}

function handleDecline() {
  auth.logout()
  snackbar.show('未同意隐私协议，已退出登录')
  router.push('/auth')
}
</script>

<template>
  <MDialog
    :open="open"
    size="lg"
    :dismissible="false"
    :show-close="false"
    icon="shield"
    :title="isUpdate ? '隐私协议已更新，请重新确认' : '请阅读并同意隐私协议'"
  >
    <div class="space-y-4">
      <MBanner tone="info" :title="isUpdate ? `协议已更新至 v${requiredVersion}` : '合规使用提示'">
        {{
          isUpdate
            ? `我们于 ${PRIVACY_POLICY_UPDATED_AT} 更新了《隐私协议》，请阅读并同意后继续使用；如不同意，可选择退出登录。`
            : `为保障你的账号与数据安全，请阅读并同意《隐私协议》（v${requiredVersion}）与《用户协议》后继续使用；如不同意，可选择退出登录。`
        }}
      </MBanner>

      <div class="flex flex-wrap items-center justify-between gap-2">
        <MTabs v-model="activeDoc" :items="docTabs" />
        <MTag :label="`当前版本 v${requiredVersion}`" tone="primary" />
      </div>

      <div class="max-h-[45dvh] space-y-4 overflow-y-auto rounded-xl border border-outline-variant/60 bg-surface-container-low p-4">
        <template v-if="activeDoc === 'privacy'">
          <section v-for="section in PRIVACY_POLICY_SECTIONS" :key="section.title" class="space-y-1.5">
            <h3 class="typescale-title-sm font-semibold text-on-surface">{{ section.title }}</h3>
            <ul class="list-disc space-y-1 pl-5 typescale-body-sm text-on-surface-variant">
              <li v-for="item in section.items" :key="item">{{ item }}</li>
            </ul>
          </section>
        </template>
        <template v-else>
          <section v-for="section in TERMS_OF_SERVICE_SECTIONS" :key="section.title" class="space-y-1.5">
            <h3 class="typescale-title-sm font-semibold text-on-surface">{{ section.title }}</h3>
            <ul class="list-disc space-y-1 pl-5 typescale-body-sm text-on-surface-variant">
              <li v-for="item in section.items" :key="item">{{ item }}</li>
            </ul>
          </section>
        </template>
      </div>

      <MBanner v-if="error" tone="error">{{ error }}</MBanner>
    </div>

    <template #actions>
      <MButton
        variant="text"
        tone="error"
        :disabled="submitting"
        @click="handleDecline"
      >
        不同意并退出登录
      </MButton>
      <MButton
        variant="filled"
        :loading="submitting"
        @click="handleAgree"
      >
        同意并继续使用
      </MButton>
    </template>
  </MDialog>
</template>
