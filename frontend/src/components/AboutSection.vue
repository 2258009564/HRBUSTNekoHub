<script setup lang="ts">
import { onMounted, ref } from 'vue'
import LegalDocDialog, { type LegalDocKind } from './LegalDocDialog.vue'
import OpenSourceLicensesDialog from './OpenSourceLicensesDialog.vue'
import {
  GITHUB_ISSUES_API_URL,
  GITHUB_ISSUES_URL,
  GITHUB_REPO_URL,
  PRIVACY_POLICY_UPDATED_AT,
  PRIVACY_POLICY_VERSION,
  PROJECT_LICENSE,
} from '../data/legal'
import { MBanner, MButton, MCard, MIcon, MLoadingIndicator, MTag } from '../m3'
import { useAuthStore } from '../stores/auth'
import { formatDateTime } from '../utils/format'

interface GitHubIssue {
  id: number
  number: number
  title: string
  html_url: string
  created_at: string
  comments: number
  user?: { login: string }
  labels?: Array<{ id: number; name: string }>
  pull_request?: unknown
}

const auth = useAuthStore()

const legalDialogOpen = ref(false)
const legalDialogKind = ref<LegalDocKind>('privacy')
const licensesDialogOpen = ref(false)

const issues = ref<GitHubIssue[]>([])
const issuesLoading = ref(false)
const issuesError = ref('')

function openPrivacy() {
  legalDialogKind.value = 'privacy'
  legalDialogOpen.value = true
}

function openTerms() {
  legalDialogKind.value = 'terms'
  legalDialogOpen.value = true
}

async function fetchGitHubIssues() {
  issuesLoading.value = true
  issuesError.value = ''
  try {
    const res = await fetch(GITHUB_ISSUES_API_URL, {
      headers: { Accept: 'application/vnd.github+json' },
    })
    if (!res.ok) {
      throw new Error(`GitHub API 请求失败（${res.status}）`)
    }
    const data = (await res.json()) as GitHubIssue[]
    issues.value = data.filter((item) => !item.pull_request)
  } catch (e) {
    issuesError.value = (e as Error).message || '暂无法拉取 GitHub Issue 列表'
  } finally {
    issuesLoading.value = false
  }
}

onMounted(() => {
  fetchGitHubIssues()
})
</script>

<template>
  <div class="space-y-4">
    <!-- 1. 项目介绍与仓库 -->
    <MCard variant="outlined" padding="lg" bare-mobile>
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="flex min-w-0 items-center gap-3.5">
          <picture class="shrink-0">
            <source srcset="/hrbustnekohub.webp" type="image/webp" />
            <img
              src="/hrbustnekohub.png"
              alt="HRBUSTNekoHub 喵喵枢纽"
              width="192"
              height="192"
              class="h-14 w-14 rounded-2xl object-contain"
            />
          </picture>
          <div class="min-w-0 space-y-1">
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="typescale-title-lg font-semibold text-on-surface">HRBUSTNekoHub 喵喵枢纽</h2>
              <MTag :label="PROJECT_LICENSE.license" tone="neutral" />
            </div>
            <p class="typescale-body-sm text-on-surface-variant">
              哈尔滨理工大学开源学习资料共享平台。
            </p>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <a
            :href="GITHUB_REPO_URL"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex"
          >
            <MButton variant="filled" size="s" icon="open_in_new">
              GitHub 仓库
            </MButton>
          </a>
          <a
            :href="GITHUB_ISSUES_URL"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex"
          >
            <MButton variant="tonal" size="s" icon="flag">
              问题反馈 / Issue
            </MButton>
          </a>
        </div>
      </div>

      <div class="mt-4 rounded-2xl bg-surface-container-low p-3.5">
        <p class="typescale-label-md text-on-surface-variant">开源仓库地址</p>
        <a
          :href="GITHUB_REPO_URL"
          target="_blank"
          rel="noopener noreferrer"
          class="mt-1 inline-flex items-center gap-1 break-all typescale-body-sm font-medium text-primary hover:underline"
        >
          <span>{{ GITHUB_REPO_URL }}</span>
          <MIcon name="open_in_new" :size="15" class="shrink-0" />
        </a>
      </div>
    </MCard>

    <!-- 2. 隐私协议、用户协议与版权声明 -->
    <MCard variant="outlined" padding="lg" bare-mobile>
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="space-y-1">
          <h3 class="typescale-title-md font-semibold text-on-surface">隐私协议与社区规范</h3>
          <p class="typescale-body-sm text-on-surface-variant">
            当前协议版本 v{{ PRIVACY_POLICY_VERSION }}（更新于 {{ PRIVACY_POLICY_UPDATED_AT }}）
            <template v-if="auth.isLoggedIn && auth.user?.privacy_agreed_at">
              · 你已于 {{ formatDateTime(auth.user.privacy_agreed_at) }} 同意
            </template>
          </p>
        </div>

        <div class="flex flex-wrap gap-2">
          <MButton variant="tonal" size="s" icon="shield" @click="openPrivacy">
            查看隐私协议
          </MButton>
          <MButton variant="outlined" size="s" icon="description" @click="openTerms">
            用户协议与版权声明
          </MButton>
        </div>
      </div>
    </MCard>

    <!-- 3. 开源许可入口 -->
    <MCard variant="outlined" padding="lg" bare-mobile>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="space-y-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="typescale-title-md font-semibold text-on-surface">开源许可</h3>
            <MTag :label="PROJECT_LICENSE.license" tone="neutral" />
          </div>
          <p class="typescale-body-sm text-on-surface-variant">
            本项目采用 {{ PROJECT_LICENSE.license }} 协议开源，点击查看本项目及第三方开源组件许可详情。
          </p>
        </div>
        <MButton
          variant="tonal"
          size="s"
          icon="description"
          @click="licensesDialogOpen = true"
        >
          查看开源许可
        </MButton>
      </div>
    </MCard>

    <!-- 4. 社区共建：自动拉取 GitHub 开放 Issue -->
    <MCard variant="outlined" padding="lg" bare-mobile>
      <div class="space-y-4">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="space-y-1">
            <h3 class="typescale-title-md font-semibold text-on-surface">社区共建</h3>
            <p class="typescale-body-sm text-on-surface-variant">
              实时同步 GitHub 仓库当前开放的 Issue，欢迎认领任务、提出建议或提交 Pull Request。
            </p>
          </div>
          <div class="flex items-center gap-2">
            <MButton
              variant="text"
              size="s"
              icon="refresh"
              :loading="issuesLoading"
              @click="fetchGitHubIssues"
            >
              刷新
            </MButton>
            <a
              :href="GITHUB_ISSUES_URL"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex"
            >
              <MButton variant="tonal" size="s" icon="open_in_new">
                前往 GitHub Issues
              </MButton>
            </a>
          </div>
        </div>

        <div v-if="issuesLoading" class="flex flex-col items-center justify-center gap-2 py-8">
          <MLoadingIndicator :size="36" label="正在获取 GitHub Issue 列表..." />
          <p class="typescale-body-sm text-on-surface-variant">正在同步 GitHub Issue 列表...</p>
        </div>

        <MBanner v-else-if="issuesError" tone="warning" title="未能自动加载 Issue">
          {{ issuesError }}，你可以直接点击右上角前往 GitHub Issues 查看。
        </MBanner>

        <div
          v-else-if="issues.length === 0"
          class="rounded-2xl bg-surface-container-low px-4 py-6 text-center typescale-body-sm text-on-surface-variant"
        >
          当前暂无开放中的 Issue，欢迎前往 GitHub 提交建议或反馈问题！
        </div>

        <div v-else class="space-y-2">
          <a
            v-for="issue in issues"
            :key="issue.id"
            :href="issue.html_url"
            target="_blank"
            rel="noopener noreferrer"
            class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-outline-variant/60 bg-surface-container-low px-3.5 py-2.5 transition-colors spring-effects-fast hover:border-primary/40 hover:bg-surface-container"
          >
            <div class="min-w-0 flex-1 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <span class="shrink-0 typescale-label-md font-semibold text-primary">
                  #{{ issue.number }}
                </span>
                <span class="min-w-0 truncate typescale-label-lg font-medium text-on-surface">
                  {{ issue.title }}
                </span>
              </div>
              <div class="flex flex-wrap items-center gap-2 typescale-body-sm text-on-surface-variant">
                <span v-if="issue.user?.login">@{{ issue.user.login }}</span>
                <span>· {{ formatDateTime(issue.created_at) }}</span>
                <span v-if="issue.comments > 0">· {{ issue.comments }} 条讨论</span>
              </div>
            </div>

            <div class="flex shrink-0 flex-wrap items-center gap-1.5">
              <MTag
                v-for="label in (issue.labels || []).slice(0, 3)"
                :key="label.id"
                :label="label.name"
                tone="neutral"
              />
              <MIcon name="open_in_new" :size="16" class="text-on-surface-variant" />
            </div>
          </a>
        </div>
      </div>
    </MCard>

    <!-- 5. 底部小标签：非官方标识与服务器位置 -->
    <div class="flex flex-wrap items-center justify-start gap-2 pt-1">
      <span class="inline-flex items-center gap-1.5 rounded-full border border-outline-variant/60 bg-surface-container-low px-3 py-1 typescale-label-md text-on-surface-variant">
        <span class="inline-flex h-4 w-4 shrink-0 overflow-hidden rounded-full border border-outline-variant/60 bg-white">
          <img
            src="/HRBUST.png"
            alt="哈尔滨理工大学"
            width="32"
            height="32"
            class="h-full w-full object-cover"
          />
        </span>
        <span>哈尔滨理工大学非官方平台</span>
      </span>

      <span class="inline-flex items-center gap-1.5 rounded-full border border-outline-variant/60 bg-surface-container-low px-3 py-1 typescale-label-md text-on-surface-variant">
        <span class="inline-flex h-4 w-4 shrink-0 overflow-hidden rounded-full border border-outline-variant/60 bg-surface">
          <img
            src="/hk.svg"
            alt="香港特别行政区"
            width="32"
            height="32"
            class="h-full w-full object-cover"
          />
        </span>
        <span>服务器位于香港特别行政区</span>
      </span>
    </div>

    <LegalDocDialog
      v-model:open="legalDialogOpen"
      :kind="legalDialogKind"
    />

    <OpenSourceLicensesDialog v-model:open="licensesDialogOpen" />
  </div>
</template>
