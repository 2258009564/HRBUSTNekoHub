<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { getAIUsage, getDashboard, setMaterialFeatured, updateAIPricing } from '../api/admin'
import {
  MBanner,
  MButton,
  MCard,
  MEmptyState,
  MIcon,
  MProgressLinear,
  MSegmentedButton,
  MSkeleton,
  MTag,
  MTextField,
  useSnackbar,
} from '../m3'
import type { AIUsageData, DashboardData, DashboardTopMaterial } from '../types'
import { formatBytes, formatDateTime } from '../utils/format'
import { auditActionLabel, auditCategoryLabel } from '../utils/audit'

const router = useRouter()
const snackbar = useSnackbar()

const data = ref<DashboardData | null>(null)
const aiUsage = ref<AIUsageData | null>(null)
const loading = ref(true)
const error = ref('')
const togglingId = ref<number | null>(null)
const rangeDays = ref(7)
const rangeOptions = [
  { value: 7, label: '近 7 天' },
  { value: 30, label: '近 30 天' },
]

const pricingForm = ref({
  input: '0',
  cached: '0',
  output: '0',
})
const savingPricing = ref(false)

async function load(days = rangeDays.value) {
  loading.value = true
  error.value = ''
  try {
    const [dashRes, aiRes] = await Promise.all([getDashboard(days), getAIUsage()])
    rangeDays.value = days
    data.value = dashRes
    aiUsage.value = aiRes
    pricingForm.value = {
      input: String(aiRes.pricing.input_price_per_million ?? 0),
      cached: String(aiRes.pricing.cached_input_price_per_million ?? 0),
      output: String(aiRes.pricing.output_price_per_million ?? 0),
    }
  } catch (e) {
    error.value = (e as Error).message || '加载运营看板数据失败'
  } finally {
    loading.value = false
  }
}

async function savePricing() {
  const input = Number(pricingForm.value.input)
  const cached = Number(pricingForm.value.cached)
  const output = Number(pricingForm.value.output)
  if ([input, cached, output].some((v) => !Number.isFinite(v) || v < 0)) {
    snackbar.error('请输入有效的非负单价（元 / 百万 Token）')
    return
  }
  savingPricing.value = true
  try {
    await updateAIPricing({
      input_price_per_million: input,
      cached_input_price_per_million: cached,
      output_price_per_million: output,
    })
    aiUsage.value = await getAIUsage()
    snackbar.show('AI 计费单价已保存并重新计算费用')
  } catch (e) {
    snackbar.error((e as Error).message || '保存单价失败')
  } finally {
    savingPricing.value = false
  }
}

function formatTokens(n: number): string {
  return (n ?? 0).toLocaleString('zh-CN')
}

function formatRMB(n: number): string {
  return (n ?? 0).toFixed(4)
}

async function toggleFeatured(item: DashboardTopMaterial) {
  togglingId.value = item.id
  try {
    const next = !item.is_featured
    await setMaterialFeatured(item.id, next)
    item.is_featured = next
    if (data.value) {
      data.value.summary.featured_materials = Math.max(
        0,
        data.value.summary.featured_materials + (next ? 1 : -1),
      )
    }
    snackbar.show(next ? `已将「${item.title}」设为精选` : `已取消「${item.title}」的精选`)
  } catch (e) {
    snackbar.error((e as Error).message || '操作失败')
  } finally {
    togglingId.value = null
  }
}

const verifiedPercent = computed(() => {
  if (!data.value || data.value.summary.total_users <= 0) return 0
  return Math.round((data.value.summary.verified_users / data.value.summary.total_users) * 100)
})

const storagePercent = computed(() =>
  Math.min(100, Math.round(data.value?.storage.usage_percent ?? 0)),
)

const highUsageBuckets = computed(() =>
  (data.value?.storage.buckets ?? []).filter((b) => b.enabled && b.usage_percent >= 80),
)

const trendMax = computed(() => {
  const points = data.value?.daily_trend ?? []
  let max = 1
  for (const p of points) {
    max = Math.max(max, p.materials, p.comments, p.users)
  }
  return max
})

const maxExtCount = computed(() => {
  const items = data.value?.file_ext_breakdown ?? []
  return Math.max(1, ...items.map((item) => item.count))
})

const maxMajorCount = computed(() => {
  const items = data.value?.top_majors ?? []
  return Math.max(1, ...items.map((item) => item.material_count))
})

function barHeightPercent(value: number): number {
  if (value <= 0) return 0
  return Math.max(8, Math.round((value / trendMax.value) * 100))
}

const ops = computed(() => data.value?.ops)
const recentAudit = computed(() => data.value?.audit?.recent ?? [])
const auditToday = computed(() => data.value?.audit?.today_by_category ?? [])
const topErrorRoutes = computed(() => ops.value?.top_error_routes ?? [])

function setRange(days: number) {
  if (rangeDays.value === days) return
  void load(days)
}

function formatDuration(seconds: number): string {
  const s = Math.max(0, seconds ?? 0)
  const days = Math.floor(s / 86400)
  const hours = Math.floor((s % 86400) / 3600)
  if (days > 0) return `${days} 天 ${hours} 小时`
  const minutes = Math.floor((s % 3600) / 60)
  return `${hours} 小时 ${minutes} 分`
}

onMounted(() => load())
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="typescale-title-lg text-on-surface">运营概览看板</h2>
        <p class="mt-0.5 typescale-body-sm text-on-surface-variant">
          实时汇聚全站资料、互动、用户、审核与 R2 多号池存储容量状态
          <template v-if="data?.generated_at"> · 更新于 {{ formatDateTime(data.generated_at) }}</template>
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <MButton
          v-if="data && data.summary.pending_reports > 0"
          variant="tonal"
          tone="error"
          size="s"
          icon="flag"
          @click="router.push({ name: 'reports' })"
        >
          待处理举报 ({{ data.summary.pending_reports }})
        </MButton>
        <MButton
          variant="tonal"
          size="s"
          icon="workspace_premium"
          @click="router.push({ name: 'featured' })"
        >
          精选管理
        </MButton>
        <MSegmentedButton
          :model-value="rangeDays"
          :items="rangeOptions"
          density="compact"
          aria-label="趋势时间范围"
          @update:model-value="setRange(Number($event))"
        />
        <MButton variant="outlined" size="s" icon="refresh" :loading="loading" @click="load">
          刷新数据
        </MButton>
      </div>
    </div>

    <MBanner v-if="error" tone="error" title="看板数据加载失败">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <span>{{ error }}</span>
        <MButton variant="tonal" size="xs" @click="load">重试</MButton>
      </div>
    </MBanner>

    <div v-else-if="loading && !data" class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <MCard v-for="i in 4" :key="i" variant="outlined">
        <MSkeleton variant="text" :lines="3" />
      </MCard>
    </div>

    <template v-else-if="data">
      <MBanner v-if="highUsageBuckets.length > 0" tone="warning" title="存储桶容量告警">
        以下启用节点使用率已超过 80%：{{ highUsageBuckets.map((b) => `${b.name} (${b.usage_percent}%)`).join('、') }}，请及时扩容或添加新存储桶。
      </MBanner>

      <!-- 核心统计 KPI 卡片 -->
      <section aria-label="核心运营指标" class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <MCard variant="outlined" class="space-y-2.5">
          <div class="flex items-center justify-between text-on-surface-variant">
            <span class="typescale-label-lg">已发布资料</span>
            <span class="inline-flex h-9 w-9 items-center justify-center rounded-xl bg-primary-container text-on-primary-container">
              <MIcon name="description" :size="20" filled />
            </span>
          </div>
          <p class="typescale-headline-md font-semibold tabular-nums text-on-surface">
            {{ data.summary.active_materials }}
          </p>
          <div class="flex flex-wrap items-center gap-2 typescale-body-sm text-on-surface-variant">
            <span>精选 {{ data.summary.featured_materials }}</span>
            <span aria-hidden="true">·</span>
            <span>待确认 {{ data.summary.pending_materials }}</span>
            <span aria-hidden="true">·</span>
            <span>已过时 {{ data.summary.outdated_materials ?? 0 }}</span>
            <span v-if="data.summary.outdated_feedback_materials" aria-hidden="true">·</span>
            <span v-if="data.summary.outdated_feedback_materials" class="text-warning">
              待核过时 {{ data.summary.outdated_feedback_materials }}
            </span>
            <span aria-hidden="true">·</span>
            <span class="text-primary">7日 +{{ data.summary.new_materials_7d }}</span>
            <span aria-hidden="true">·</span>
            <span>24h 上传 {{ data.summary.uploads_24h ?? 0 }}</span>
            <template v-if="(data.summary.stale_pending_materials ?? 0) > 0">
              <span aria-hidden="true">·</span>
              <span class="text-warning">待处理上传 {{ data.summary.stale_pending_materials }}</span>
            </template>
          </div>
        </MCard>

        <MCard variant="outlined" class="space-y-2.5">
          <div class="flex items-center justify-between text-on-surface-variant">
            <span class="typescale-label-lg">累计下载与互动</span>
            <span class="inline-flex h-9 w-9 items-center justify-center rounded-xl bg-secondary-container text-on-secondary-container">
              <MIcon name="download" :size="20" />
            </span>
          </div>
          <p class="typescale-headline-md font-semibold tabular-nums text-on-surface">
            {{ data.summary.total_downloads }}
          </p>
          <div class="flex flex-wrap items-center gap-2 typescale-body-sm text-on-surface-variant tabular-nums">
            <span>赞 {{ data.summary.total_likes }}</span>
            <span aria-hidden="true">·</span>
            <span>收藏 {{ data.summary.total_favorites }}</span>
            <span aria-hidden="true">·</span>
            <span>分享 {{ data.summary.total_shares }}</span>
          </div>
        </MCard>

        <MCard variant="outlined" class="space-y-2.5">
          <div class="flex items-center justify-between text-on-surface-variant">
            <span class="typescale-label-lg">注册同学</span>
            <span class="inline-flex h-9 w-9 items-center justify-center rounded-xl bg-tertiary-container text-on-tertiary-container">
              <MIcon name="group" :size="20" filled />
            </span>
          </div>
          <p class="typescale-headline-md font-semibold tabular-nums text-on-surface">
            {{ data.summary.total_users }}
          </p>
          <div class="flex flex-wrap items-center gap-2 typescale-body-sm text-on-surface-variant">
            <span>认证 {{ data.summary.verified_users }} ({{ verifiedPercent }}%)</span>
            <span aria-hidden="true">·</span>
            <span>精选作者 {{ data.summary.featured_authors ?? 0 }}</span>
            <span aria-hidden="true">·</span>
            <span>禁言 {{ data.summary.banned_users }}</span>
            <span aria-hidden="true">·</span>
            <span class="text-primary">7日 +{{ data.summary.new_users_7d }}</span>
          </div>
        </MCard>

        <MCard variant="outlined" class="space-y-2.5">
          <div class="flex items-center justify-between text-on-surface-variant">
            <span class="typescale-label-lg">评论与审核队列</span>
            <span
              :class="[
                'inline-flex h-9 w-9 items-center justify-center rounded-xl',
                data.summary.pending_reports > 0
                  ? 'bg-error-container text-on-error-container'
                  : 'bg-success-container text-on-success-container',
              ]"
            >
              <MIcon :name="data.summary.pending_reports > 0 ? 'flag' : 'cloud_done'" :size="20" filled />
            </span>
          </div>
          <p class="typescale-headline-md font-semibold tabular-nums text-on-surface">
            {{ data.summary.pending_reports }}
            <span class="typescale-body-md font-normal text-on-surface-variant">条待审</span>
          </p>
          <div class="flex flex-wrap items-center gap-2 typescale-body-sm text-on-surface-variant tabular-nums">
            <span>资料 {{ data.summary.pending_material_reports }}</span>
            <span aria-hidden="true">/</span>
            <span>评论 {{ data.summary.pending_comment_reports }}</span>
            <span aria-hidden="true">/</span>
            <span>动态 {{ data.summary.pending_dynamic_reports ?? 0 }}</span>
            <span aria-hidden="true">·</span>
            <span>申诉 {{ data.summary.pending_appeals ?? 0 }}</span>
            <span aria-hidden="true">·</span>
            <span>动态总数 {{ data.summary.total_dynamics ?? 0 }}</span>
            <span aria-hidden="true">·</span>
            <button
              type="button"
              class="cursor-pointer font-medium text-primary hover:underline"
              @click="router.push({ name: 'moderation' })"
            >
              临时隐藏 {{ data.summary.total_hidden_contents ?? 0 }}
            </button>
          </div>
        </MCard>
      </section>

      <!-- 运行状态 + 审计动态 -->
      <section class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <MCard variant="outlined" class="space-y-4">
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div>
              <div class="flex items-center gap-2">
                <MIcon name="bar_chart" :size="20" filled class="text-primary" />
                <h3 class="typescale-title-md text-on-surface">运行状态</h3>
                <MTag v-if="ops" :label="`自启动 ${formatDuration(ops.uptime_seconds)}`" tone="secondary" />
              </div>
              <p class="mt-1 typescale-body-sm text-on-surface-variant">
                进程内累计指标，重启后清零；用于快速判断限流与上传链路是否异常
              </p>
            </div>
            <MButton variant="text" size="s" icon="refresh" :loading="loading" @click="load(rangeDays)">
              刷新
            </MButton>
          </div>

          <MEmptyState
            v-if="!ops || ops.requests_total === 0"
            icon="bar_chart"
            title="暂无运行指标"
            description="产生流量后这里会显示请求量、错误率、延迟与限流命中"
          />
          <template v-else>
            <div class="grid grid-cols-2 gap-3 sm:grid-cols-3">
              <div class="rounded-2xl bg-surface-container-low px-3 py-2.5">
                <p class="typescale-label-sm text-on-surface-variant">请求总量</p>
                <p class="typescale-title-lg tabular-nums text-on-surface">{{ ops.requests_total }}</p>
              </div>
              <div class="rounded-2xl bg-surface-container-low px-3 py-2.5">
                <p class="typescale-label-sm text-on-surface-variant">5xx 错误率</p>
                <p :class="['typescale-title-lg tabular-nums', ops.error_rate_percent > 1 ? 'text-error' : 'text-on-surface']">
                  {{ ops.error_rate_percent }}%
                </p>
                <p class="typescale-label-sm tabular-nums text-on-surface-variant">4xx {{ ops.status_4xx }} · 5xx {{ ops.status_5xx }}</p>
              </div>
              <div class="rounded-2xl bg-surface-container-low px-3 py-2.5">
                <p class="typescale-label-sm text-on-surface-variant">P95 延迟</p>
                <p class="typescale-title-lg tabular-nums text-on-surface">{{ ops.latency_p95_ms }} ms</p>
              </div>
              <div class="rounded-2xl bg-surface-container-low px-3 py-2.5">
                <p class="typescale-label-sm text-on-surface-variant">限流命中 (429)</p>
                <p class="typescale-title-lg tabular-nums text-on-surface">{{ ops.rate_limited_total }}</p>
              </div>
              <div class="rounded-2xl bg-surface-container-low px-3 py-2.5">
                <p class="typescale-label-sm text-on-surface-variant">上传预签名</p>
                <p class="typescale-title-lg tabular-nums text-on-surface">
                  {{ ops.upload_presign_success }}
                  <span class="typescale-body-sm font-normal text-on-surface-variant">成功 / {{ ops.upload_presign_failed }} 失败</span>
                </p>
              </div>
              <div class="rounded-2xl bg-surface-container-low px-3 py-2.5">
                <p class="typescale-label-sm text-on-surface-variant">上传确认</p>
                <p class="typescale-title-lg tabular-nums text-on-surface">
                  {{ ops.upload_confirm_success }}
                  <span class="typescale-body-sm font-normal text-on-surface-variant">成功 / {{ ops.upload_confirm_failed }} 失败</span>
                </p>
              </div>
            </div>

            <div v-if="topErrorRoutes.length > 0" class="space-y-1.5">
              <p class="typescale-label-lg text-on-surface-variant">错误最多的接口</p>
              <div class="divide-y divide-outline-variant/40 rounded-2xl border border-outline-variant/50">
                <div
                  v-for="route in topErrorRoutes"
                  :key="route.route"
                  class="flex items-center justify-between gap-3 px-3 py-2 typescale-body-sm"
                >
                  <span class="truncate font-mono text-on-surface-variant">{{ route.route }}</span>
                  <span class="shrink-0 tabular-nums text-on-surface">
                    {{ route.count }}
                    <span v-if="route.server_errors" class="text-error"> (5xx {{ route.server_errors }})</span>
                  </span>
                </div>
              </div>
            </div>
          </template>
        </MCard>

        <MCard variant="outlined" class="space-y-4">
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div>
              <div class="flex items-center gap-2">
                <MIcon name="history" :size="20" filled class="text-primary" />
                <h3 class="typescale-title-md text-on-surface">审计动态</h3>
              </div>
              <p class="mt-1 typescale-body-sm text-on-surface-variant">
                今日管理操作、认证事件与用户关键动作
              </p>
            </div>
            <MButton variant="text" size="s" icon="open_in_new" @click="router.push({ name: 'audit-logs' })">
              审计日志
            </MButton>
          </div>

          <div v-if="auditToday.length > 0" class="flex flex-wrap gap-2">
            <MTag
              v-for="item in auditToday"
              :key="item.category"
              :label="`${auditCategoryLabel(item.category)} · ${item.count}`"
              tone="secondary"
            />
          </div>

          <MEmptyState
            v-if="recentAudit.length === 0"
            icon="history"
            title="暂无审计记录"
            description="登录、管理操作与上传确认会实时写入"
          />
          <div v-else class="divide-y divide-outline-variant/40">
            <button
              v-for="item in recentAudit"
              :key="item.id"
              type="button"
              class="flex w-full cursor-pointer items-start justify-between gap-3 px-1 py-2.5 text-left hover:bg-surface-container-low"
              @click="router.push({ name: 'audit-logs' })"
            >
              <span class="min-w-0">
                <span class="block truncate typescale-body-md text-on-surface">{{ auditActionLabel(item.action) }}</span>
                <span class="block truncate typescale-body-sm text-on-surface-variant">
                  {{ item.actor_name || '游客' }}<template v-if="item.target_label"> · {{ item.target_label }}</template>
                </span>
              </span>
              <span class="shrink-0 typescale-label-sm text-on-surface-variant">{{ formatDateTime(item.created_at) }}</span>
            </button>
          </div>
        </MCard>
      </section>

      <!-- 存储容量总览 -->
      <MCard variant="outlined" class="space-y-4">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <div class="flex items-center gap-2">
              <MIcon name="database" :size="20" filled class="text-primary" />
              <h3 class="typescale-title-md text-on-surface">R2 多号池存储容量</h3>
              <MTag
                :label="`${data.storage.enabled_bucket_count} / ${data.storage.bucket_count} 节点启用`"
                tone="secondary"
              />
            </div>
            <p class="mt-1 typescale-body-sm text-on-surface-variant">
              总已用 {{ formatBytes(data.storage.total_used_bytes) }} / 总配额 {{ formatBytes(data.storage.total_quota_bytes) }}，
              剩余可用 {{ formatBytes(data.storage.total_available_bytes) }}（使用率 {{ data.storage.usage_percent }}%）
            </p>
          </div>
          <MButton variant="text" size="s" icon="open_in_new" @click="router.push({ name: 'buckets' })">
            管理存储池
          </MButton>
        </div>

        <MProgressLinear
          :value="storagePercent"
          aria-label="存储池总容量使用率"
        />

        <MEmptyState
          v-if="data.storage.buckets.length === 0"
          icon="database"
          title="尚未配置存储桶"
          description="前往存储池添加 Cloudflare R2 / S3 节点以启用文件上传"
        />

        <div
          v-else
          class="grid gap-3 pt-1 [grid-template-columns:repeat(auto-fill,minmax(min(100%,260px),1fr))]"
        >
          <div
            v-for="bucket in data.storage.buckets"
            :key="bucket.id"
            class="space-y-2 rounded-2xl border border-outline-variant/50 bg-surface-container-low px-4 py-3"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="min-w-0">
                <p class="truncate typescale-title-sm text-on-surface">{{ bucket.name }}</p>
                <p class="truncate font-mono typescale-label-sm text-on-surface-variant">
                  {{ bucket.id }} · {{ bucket.material_count }} 份资料
                </p>
              </div>
              <MTag
                :label="bucket.enabled ? '启用中' : '已停用'"
                :tone="bucket.enabled ? 'success' : 'neutral'"
              />
            </div>
            <div class="flex items-center justify-between typescale-label-sm tabular-nums text-on-surface-variant">
              <span>{{ formatBytes(bucket.used_bytes) }} / {{ formatBytes(bucket.quota_bytes) }}</span>
              <span>{{ bucket.usage_percent }}%</span>
            </div>
            <MProgressLinear
              :value="Math.min(100, Math.round(bucket.usage_percent))"
              :aria-label="`${bucket.name} 容量使用率`"
            />
          </div>
        </div>
      </MCard>

      <!-- 近 N 日趋势 + 格式/专业分布 -->
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <MCard variant="outlined" class="space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <MIcon name="trending_up" :size="20" class="text-primary" />
              <h3 class="typescale-title-md text-on-surface">近 {{ data.range_days ?? rangeDays }} 日活跃趋势</h3>
            </div>
            <div class="flex items-center gap-3 typescale-label-sm text-on-surface-variant">
              <span class="inline-flex items-center gap-1">
                <span class="h-2.5 w-2.5 rounded-xs bg-primary" /> 上传资料
              </span>
              <span class="inline-flex items-center gap-1">
                <span class="h-2.5 w-2.5 rounded-xs bg-tertiary" /> 新增评论
              </span>
              <span class="inline-flex items-center gap-1">
                <span class="h-2.5 w-2.5 rounded-xs bg-secondary" /> 新用户
              </span>
            </div>
          </div>

          <figure class="space-y-2">
            <div
              class="grid h-44 items-end gap-1 rounded-2xl bg-surface-container-low px-3 pt-4 pb-3"
              :style="{ gridTemplateColumns: `repeat(${Math.max(1, data.daily_trend.length)}, minmax(0, 1fr))` }"
            >
              <div
                v-for="(day, idx) in data.daily_trend"
                :key="day.date"
                class="flex h-full flex-col items-center justify-end gap-1.5"
                :title="`${day.date}：资料 ${day.materials} · 评论 ${day.comments} · 用户 ${day.users}`"
              >
                <div class="flex w-full flex-1 items-end justify-center gap-1">
                  <div
                    class="w-full max-w-2.5 rounded-t-sm bg-primary transition-[height] spring-effects-fast"
                    :style="{ height: `${barHeightPercent(day.materials)}%` }"
                  />
                  <div
                    class="w-full max-w-2.5 rounded-t-sm bg-tertiary transition-[height] spring-effects-fast"
                    :style="{ height: `${barHeightPercent(day.comments)}%` }"
                  />
                  <div
                    class="w-full max-w-2.5 rounded-t-sm bg-secondary transition-[height] spring-effects-fast"
                    :style="{ height: `${barHeightPercent(day.users)}%` }"
                  />
                </div>
                <span
                  v-if="(data.range_days ?? rangeDays) <= 7 || idx % 5 === 0"
                  class="typescale-label-sm tabular-nums text-on-surface-variant"
                >
                  {{ day.label }}
                </span>
              </div>
            </div>
            <figcaption class="flex flex-wrap justify-between gap-2 typescale-body-sm text-on-surface-variant tabular-nums">
              <span>近 7 日新增：资料 {{ data.summary.new_materials_7d }} 份</span>
              <span>评论 {{ data.summary.new_comments_7d }} 条</span>
              <span>用户 {{ data.summary.new_users_7d }} 人</span>
              <span>举报 {{ data.summary.new_reports_7d }} 条</span>
            </figcaption>
          </figure>
        </MCard>

        <MCard variant="outlined" class="space-y-4">
          <div class="flex items-center gap-2">
            <MIcon name="bar_chart" :size="20" class="text-primary" />
            <h3 class="typescale-title-md text-on-surface">格式占比与热门专业</h3>
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div class="space-y-2.5">
              <p class="typescale-label-md text-on-surface-variant">常见文件格式</p>
              <p v-if="data.file_ext_breakdown.length === 0" class="typescale-body-sm text-on-surface-variant">
                暂无有效资料统计
              </p>
              <div v-else class="space-y-2">
                <div v-for="ext in data.file_ext_breakdown" :key="ext.file_ext" class="space-y-1">
                  <div class="flex items-center justify-between typescale-body-sm">
                    <span class="font-medium text-on-surface">{{ ext.file_ext }}</span>
                    <span class="tabular-nums text-on-surface-variant">
                      {{ ext.count }} 份 · {{ formatBytes(ext.total_bytes) }}
                    </span>
                  </div>
                  <MProgressLinear
                    :value="Math.round((ext.count / maxExtCount) * 100)"
                    :aria-label="`${ext.file_ext} 格式数量占比`"
                  />
                </div>
              </div>
            </div>

            <div class="space-y-2.5">
              <p class="typescale-label-md text-on-surface-variant">活跃专业 Top {{ data.top_majors.length }}</p>
              <p v-if="data.top_majors.length === 0" class="typescale-body-sm text-on-surface-variant">
                暂无专业分布统计
              </p>
              <div v-else class="space-y-2">
                <div v-for="m in data.top_majors" :key="m.major_id" class="space-y-1">
                  <div class="flex items-center justify-between gap-2 typescale-body-sm">
                    <span class="truncate font-medium text-on-surface" :title="`${m.college} · ${m.major_name}`">
                      {{ m.major_name }}
                    </span>
                    <span class="shrink-0 tabular-nums text-on-surface-variant">
                      {{ m.material_count }} 份
                    </span>
                  </div>
                  <MProgressLinear
                    :value="Math.round((m.material_count / maxMajorCount) * 100)"
                    :aria-label="`${m.major_name} 资料数占比`"
                  />
                </div>
              </div>
            </div>
          </div>
        </MCard>
      </div>

      <!-- 高热度精选候选列表 -->
      <MCard variant="outlined" class="space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <MIcon name="auto_awesome" :size="20" class="text-primary" />
            <h3 class="typescale-title-md text-on-surface">高互动精选候选 Top 5</h3>
          </div>
          <MButton variant="text" size="s" icon="workspace_premium" @click="router.push({ name: 'featured' })">
            进入精选管理
          </MButton>
        </div>

        <MEmptyState
          v-if="data.top_materials.length === 0"
          icon="description"
          title="暂无已发布资料"
          description="用户上传并确认资料后，这里会自动展示高赞、高收藏、高下载候选"
        />

        <div v-else class="divide-y divide-outline-variant/40">
          <div
            v-for="item in data.top_materials"
            :key="item.id"
            class="flex flex-wrap items-center justify-between gap-3 py-3 first:pt-1 last:pb-1"
          >
            <div class="min-w-0 flex-1 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <MTag v-if="item.is_featured" label="精选" tone="warning" icon="workspace_premium" />
                <MTag :label="(item.file_ext || 'file').toUpperCase()" tone="primary" />
                <span class="truncate typescale-title-sm text-on-surface">{{ item.title }}</span>
              </div>
              <p class="typescale-body-sm text-on-surface-variant tabular-nums">
                {{ item.major_name }} · {{ item.course_name }} · 点赞 {{ item.like_count }} · 收藏 {{ item.favorite_count }} · 下载 {{ item.download_count }}
              </p>
            </div>
            <MButton
              :variant="item.is_featured ? 'tonal' : 'filled'"
              size="s"
              :icon="item.is_featured ? 'close' : 'workspace_premium'"
              :loading="togglingId === item.id"
              @click="toggleFeatured(item)"
            >
              {{ item.is_featured ? '取消精选' : '设为精选' }}
            </MButton>
          </div>
        </div>
      </MCard>

      <!-- AI 审核用量与费用统计（人民币） -->
      <MCard v-if="aiUsage" variant="outlined" class="space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <MIcon name="smart_toy" :size="20" class="text-primary" />
            <div>
              <h3 class="typescale-title-md text-on-surface">AI 审核用量与费用统计（人民币）</h3>
              <p class="typescale-body-sm text-on-surface-variant">
                统计评论发布前审核与举报 AI 初审的 Token 消耗；按百万 Token 单价实时折算费用
              </p>
            </div>
          </div>
          <MTag
            :label="`总费用 ¥${formatRMB(aiUsage.cost_rmb.total)}`"
            tone="primary"
          />
        </div>

        <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
          <div class="rounded-xl bg-surface-container px-3.5 py-2.5">
            <p class="typescale-label-md text-on-surface-variant">总输入 Token</p>
            <p class="mt-1 typescale-title-md tabular-nums text-on-surface">{{ formatTokens(aiUsage.summary.prompt_tokens) }}</p>
            <p class="typescale-label-sm text-on-surface-variant">
              未命中 {{ formatTokens(aiUsage.summary.uncached_input_tokens) }}
            </p>
          </div>
          <div class="rounded-xl bg-surface-container px-3.5 py-2.5">
            <p class="typescale-label-md text-on-surface-variant">缓存命中输入 Token</p>
            <p class="mt-1 typescale-title-md tabular-nums text-on-surface">{{ formatTokens(aiUsage.summary.cached_tokens) }}</p>
            <p class="typescale-label-sm text-on-surface-variant">费用 ¥{{ formatRMB(aiUsage.cost_rmb.cached_input) }}</p>
          </div>
          <div class="rounded-xl bg-surface-container px-3.5 py-2.5">
            <p class="typescale-label-md text-on-surface-variant">输出 Token</p>
            <p class="mt-1 typescale-title-md tabular-nums text-on-surface">{{ formatTokens(aiUsage.summary.completion_tokens) }}</p>
            <p class="typescale-label-sm text-on-surface-variant">费用 ¥{{ formatRMB(aiUsage.cost_rmb.output) }}</p>
          </div>
          <div class="rounded-xl bg-surface-container px-3.5 py-2.5">
            <p class="typescale-label-md text-on-surface-variant">调用次数</p>
            <p class="mt-1 typescale-title-md tabular-nums text-on-surface">{{ formatTokens(aiUsage.summary.call_count) }}</p>
            <p class="typescale-label-sm text-on-surface-variant">
              失败 {{ aiUsage.summary.failed_count }} · 评 {{ aiUsage.by_scene.comment_create?.call_count ?? 0 }} / 举 {{ aiUsage.by_scene.report_review?.call_count ?? 0 }}
            </p>
          </div>
          <div class="rounded-xl bg-primary-container/35 px-3.5 py-2.5">
            <p class="typescale-label-md text-on-surface-variant">合计费用（RMB）</p>
            <p class="mt-1 typescale-title-md tabular-nums text-primary">¥{{ formatRMB(aiUsage.cost_rmb.total) }}</p>
            <p class="typescale-label-sm text-on-surface-variant">未命中输入 ¥{{ formatRMB(aiUsage.cost_rmb.input) }}</p>
          </div>
        </div>

        <div class="flex flex-wrap items-end gap-3 border-t border-outline-variant/40 pt-3">
          <MTextField
            v-model="pricingForm.input"
            label="输入单价（元/百万Token）"
            type="number"
            step="0.0001"
            min="0"
            class="w-48"
          />
          <MTextField
            v-model="pricingForm.cached"
            label="缓存命中单价（元/百万Token）"
            type="number"
            step="0.0001"
            min="0"
            class="w-52"
          />
          <MTextField
            v-model="pricingForm.output"
            label="输出单价（元/百万Token）"
            type="number"
            step="0.0001"
            min="0"
            class="w-48"
          />
          <MButton
            variant="filled"
            size="s"
            icon="save"
            :loading="savingPricing"
            @click="savePricing"
          >
            保存单价
          </MButton>
        </div>
      </MCard>
    </template>
  </div>
</template>
