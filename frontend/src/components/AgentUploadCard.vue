<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { API_BASE, apiRequest } from '../api/client'
import { MBanner, MButton, MCard, MIcon, MTag, useSnackbar } from '../m3'
import { useAuthStore } from '../stores/auth'
import { formatDateTime } from '../utils/format'

const endpoint = '/api/auth/agent-key'
const auth = useAuthStore()
const snackbar = useSnackbar()

const token = ref('')
const expiresAt = ref<string | null>(null)
const busy = ref(false)
const error = ref('')
const mcpChecked = ref(false)
const mcpAvailable = ref(true)
const showMcpConfig = ref(false)

const siteOrigin = computed(() => window.location.origin)
const apiBase = computed(() =>
  API_BASE ? new URL(API_BASE, siteOrigin.value).href.replace(/\/$/, '') : siteOrigin.value,
)
const mcpUrl = computed(() => `${apiBase.value}/api/mcp`)

const mcpConfigJson = computed(() => {
  const secretPlaceholder = token.value || '<在下方生成并填入 nh_up_... 临时密钥>'
  return JSON.stringify(
    {
      mcpServers: {
        nekohub: {
          url: mcpUrl.value,
          headers: {
            Authorization: `Bearer ${secretPlaceholder}`,
          },
        },
      },
    },
    null,
    2,
  )
})

async function probeMcpHealth() {
  try {
    const res = await apiRequest<{ mcp_enabled?: boolean }>('/api/health', {
      skipUnauthorized: true,
    })
    mcpAvailable.value = res.mcp_enabled !== false
  } catch {
    mcpAvailable.value = false
  } finally {
    mcpChecked.value = true
  }
}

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

async function copyText(text: string, okMsg: string, failMsg: string) {
  try {
    await navigator.clipboard.writeText(text)
    snackbar.show(okMsg)
  } catch {
    snackbar.error(failMsg)
  }
}

function copyToken() {
  copyText(token.value, 'Agent 密钥已复制', '复制失败，请手动选中密钥复制')
}

function copyMcpUrl() {
  copyText(mcpUrl.value, 'MCP 地址已复制', '复制失败，请手动复制 MCP 地址')
}

function copyMcpConfig() {
  copyText(mcpConfigJson.value, 'MCP 配置 JSON 已复制', '复制失败，请手动复制 MCP 配置')
}

function copyAgentPrompt() {
  const apiHint = apiBase.value === siteOrigin.value ? '' : `，站点 API 基地址是 ${apiBase.value}`
  const modeHint = mcpAvailable.value
    ? `优先连接 MCP 服务 ${mcpUrl.value}（若当前环境无法使用 MCP，则自动降级遵循 ${siteOrigin.value}/agent.txt 调用普通网页接口${apiHint}）`
    : `当前未启用 MCP，请遵循 ${siteOrigin.value}/agent.txt 直接使用普通网页接口${apiHint}`
  const prompt = `请接入理工猫咖（HRBUSTNekoHub，${modeHint}），使用临时密钥 ${token.value} 登录，帮我搜索、查看或下载资料。`
  copyText(prompt, 'Agent 通用指令已复制', '复制失败，请手动复制指南链接和密钥')
}

function copyUploadPrompt() {
  const apiHint = apiBase.value === siteOrigin.value ? '' : `，站点 API 基地址是 ${apiBase.value}`
  const modeHint = mcpAvailable.value
    ? `优先通过 MCP（${mcpUrl.value}）调用工具完成上传闭环；若无法使用 MCP，则降级按 ${siteOrigin.value}/upload.txt 调用普通网页接口${apiHint}`
    : `请按 ${siteOrigin.value}/upload.txt 使用普通网页接口${apiHint}`
  const prompt = `根据 ${siteOrigin.value}/upload.txt 搜索我的学习资料，按每份资料的内容匹配对应课程或专业专题，脱敏后逐份上传到理工猫咖（HRBUSTNekoHub，${modeHint}）。临时密钥是 ${token.value}。`
  copyText(prompt, 'Agent 上传指令已复制', '复制失败，请手动复制指南链接和密钥')
}

onMounted(() => {
  probeMcpHealth()
  updateKey('GET')
})
</script>

<template>
  <MCard variant="outlined" padding="lg" bare-mobile>
    <section aria-labelledby="agent-mcp-heading" class="space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-2">
          <MIcon name="smart_toy" :size="20" class="text-primary" />
          <h2 id="agent-mcp-heading" class="typescale-title-lg text-on-surface">Agent 与 MCP 接入</h2>
        </div>
        <MTag
          v-if="mcpChecked"
          :tone="mcpAvailable ? 'success' : 'warning'"
          :icon="mcpAvailable ? 'check_circle' : 'warning'"
          :label="mcpAvailable ? 'MCP 已就绪' : '普通接口降级模式'"
        />
      </div>

      <p class="typescale-body-sm text-on-surface-variant">
        将远程 MCP 地址（或降级指南）与临时密钥交给可信的 Agent，无需暴露账号密码即可完成登录、搜索、下载资料
        <template v-if="auth.canUpload">以及脱敏上传与管理自己发布的资料</template>
        。密钥有效期为 30 分钟，仅在生成时显示一次。
      </p>

      <p v-if="!auth.canUpload" class="typescale-body-sm text-on-surface-variant">
        当前账号已支持通过 Agent 搜索与下载资料；若需通过 Agent 上传资料，请先完成校园身份认证且确保账号未被禁言。
      </p>

      <MBanner
        v-if="mcpChecked && !mcpAvailable"
        tone="warning"
        title="当前 MCP 服务未启用或暂不可达"
      >
        已自动降级为普通网页 REST 接口模式。你仍可生成下方临时密钥，并让 Agent 按「Agent 指南」（/agent.txt）调用普通接口完成登录、搜索、下载与上传。
      </MBanner>

      <div
        v-if="mcpAvailable"
        class="space-y-2 rounded-xl border border-outline-variant/60 bg-surface-container-low px-3.5 py-2.5"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="min-w-0 flex-1 space-y-0.5">
            <p class="typescale-label-sm text-on-surface-variant">MCP 远程端点（Streamable HTTP）</p>
            <code class="block break-all typescale-body-sm text-on-surface">{{ mcpUrl }}</code>
          </div>
          <div class="flex flex-wrap gap-1.5">
            <MButton variant="tonal" size="xs" icon="content_copy" @click="copyMcpUrl">
              复制 MCP 地址
            </MButton>
            <MButton
              variant="text"
              size="xs"
              icon="data_object"
              @click="showMcpConfig = !showMcpConfig"
            >
              {{ showMcpConfig ? '收起配置' : 'MCP 配置 JSON' }}
            </MButton>
          </div>
        </div>
        <div v-if="showMcpConfig" class="space-y-2 pt-1">
          <pre class="overflow-x-auto rounded-lg bg-surface-container px-3 py-2 text-xs text-on-surface">{{ mcpConfigJson }}</pre>
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="typescale-label-sm text-on-surface-variant">
              若客户端暂不支持远程 MCP，会自动降级使用 /agent.txt 中的普通网页接口。
            </span>
            <MButton variant="tonal" size="xs" icon="content_copy" @click="copyMcpConfig">
              复制配置 JSON
            </MButton>
          </div>
        </div>
      </div>

      <p v-if="expiresAt" class="typescale-body-sm text-on-surface-variant">
        当前密钥到期时间为 {{ formatDateTime(expiresAt) }}。重新生成会使旧密钥立即失效。
      </p>

      <div v-if="token" class="space-y-2 rounded-xl bg-surface-container px-3.5 py-2.5">
        <code class="block min-w-0 break-all text-on-surface">{{ token }}</code>
        <div class="flex flex-wrap items-center gap-2">
          <MButton variant="tonal" size="s" icon="content_copy" :disabled="busy" @click="copyToken">
            复制密钥
          </MButton>
          <MButton variant="tonal" size="s" icon="auto_awesome" :disabled="busy" @click="copyAgentPrompt">
            复制 Agent 指令
          </MButton>
          <MButton
            v-if="auth.canUpload"
            variant="tonal"
            size="s"
            icon="upload_file"
            :disabled="busy"
            @click="copyUploadPrompt"
          >
            复制上传指令
          </MButton>
        </div>
      </div>

      <p v-if="error" role="alert" class="typescale-body-sm text-error">{{ error }}</p>

      <div class="flex flex-wrap gap-2">
        <MButton href="/agent.txt" variant="outlined" size="s" icon="description">Agent 指南</MButton>
        <MButton href="/upload.txt" variant="outlined" size="s" icon="upload_file">上传指南</MButton>
        <MButton
          v-if="auth.isLoggedIn"
          size="s"
          :icon="expiresAt ? 'refresh' : 'link'"
          :disabled="busy"
          @click="updateKey('POST')"
        >
          {{ expiresAt ? '重新生成密钥' : '生成 Agent 密钥' }}
        </MButton>
        <MButton
          v-if="expiresAt"
          variant="text"
          tone="error"
          size="s"
          icon="delete_outline"
          :disabled="busy"
          @click="updateKey('DELETE')"
        >
          撤销密钥
        </MButton>
      </div>
    </section>
  </MCard>
</template>
