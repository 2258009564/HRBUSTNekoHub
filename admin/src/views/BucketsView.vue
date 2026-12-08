<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { createBucket, listBuckets, recalculateBucket, updateBucket } from '../api/admin'
import {
  MBanner,
  MButton,
  MCard,
  MDialog,
  MEmptyState,
  MProgressLinear,
  MSkeleton,
  MSwitch,
  MTag,
  MTextField,
  useSnackbar,
} from '../m3'
import type { StorageBucket } from '../types'
import { formatBytes } from '../utils/format'

const snackbar = useSnackbar()

const buckets = ref<StorageBucket[]>([])
const loading = ref(true)
const addOpen = ref(false)
const submitting = ref(false)
const editTarget = ref<StorageBucket | null>(null)

const newBucket = ref({
  id: '',
  name: '',
  endpoint: '',
  region: 'auto',
  bucket: '',
  access_key_id: '',
  secret_access_key: '',
  quota_gb: 9.5,
})

const editForm = ref({ name: '', quota_gb: 9.5 })

function percent(bucket: StorageBucket) {
  return Math.min(100, Math.round((bucket.used_bytes / Math.max(1, bucket.quota_bytes)) * 100))
}

async function load() {
  loading.value = true
  try {
    const res = await listBuckets()
    buckets.value = res.items
  } catch (error) {
    snackbar.error((error as Error).message || '加载存储池失败')
  } finally {
    loading.value = false
  }
}

async function toggle(bucket: StorageBucket) {
  try {
    await updateBucket(bucket.id, { enabled: !bucket.enabled })
    snackbar.show(bucket.enabled ? `已停用 ${bucket.name}` : `已启用 ${bucket.name}`)
    await load()
  } catch (error) {
    snackbar.error((error as Error).message || '更新失败')
  }
}

async function recalculate(bucket: StorageBucket) {
  try {
    await recalculateBucket(bucket.id)
    snackbar.show('已重新统计存储桶容量')
    await load()
  } catch (error) {
    snackbar.error((error as Error).message || '统计失败')
  }
}

function openEdit(bucket: StorageBucket) {
  editTarget.value = bucket
  editForm.value = {
    name: bucket.name,
    quota_gb: Number((bucket.quota_bytes / 1024 ** 3).toFixed(2)),
  }
}

async function submitEdit() {
  if (!editTarget.value) return
  submitting.value = true
  try {
    await updateBucket(editTarget.value.id, {
      name: editForm.value.name.trim(),
      quota_bytes: Math.round(editForm.value.quota_gb * 1024 ** 3),
    })
    snackbar.show('已更新存储桶配置')
    editTarget.value = null
    await load()
  } catch (error) {
    snackbar.error((error as Error).message || '更新失败')
  } finally {
    submitting.value = false
  }
}

async function submitAdd() {
  submitting.value = true
  try {
    await createBucket({
      ...newBucket.value,
      quota_bytes: Math.round(newBucket.value.quota_gb * 1024 ** 3),
    })
    snackbar.show('新存储桶已加入号池')
    addOpen.value = false
    newBucket.value = {
      id: '',
      name: '',
      endpoint: '',
      region: 'auto',
      bucket: '',
      access_key_id: '',
      secret_access_key: '',
      quota_gb: 9.5,
    }
    await load()
  } catch (error) {
    snackbar.error((error as Error).message || '添加失败')
  } finally {
    submitting.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div class="max-w-2xl">
        <h2 class="typescale-title-lg text-on-surface">R2 多号池</h2>
        <p class="mt-1 typescale-body-md text-on-surface-variant">
          支持挂载多个同学的 10GB Cloudflare R2 存储桶，上传时自动选择剩余空间最充足的启用节点。
        </p>
      </div>
      <MButton variant="filled" icon="add" @click="addOpen = true">添加存储桶</MButton>
    </div>

    <div v-if="loading" class="grid gap-4 [grid-template-columns:repeat(auto-fill,minmax(min(100%,320px),1fr))]">
      <MCard v-for="index in 2" :key="index" variant="outlined">
        <MSkeleton variant="text" :lines="4" />
      </MCard>
    </div>

    <MEmptyState
      v-else-if="buckets.length === 0"
      icon="database"
      title="尚未配置任何存储桶"
      description="可以在 .env 的 S3_POOL_JSON 里配置，或点击右上角添加"
    >
      <template #actions>
        <MButton variant="filled" icon="add" @click="addOpen = true">添加存储桶</MButton>
      </template>
    </MEmptyState>

    <div v-else class="grid gap-4 [grid-template-columns:repeat(auto-fill,minmax(min(100%,320px),1fr))]">
      <MCard v-for="bucket in buckets" :key="bucket.id" variant="outlined" class="space-y-3">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="typescale-title-md text-on-surface">{{ bucket.name }}</span>
              <MTag :label="bucket.id" tone="neutral" />
            </div>
            <p class="mt-1 truncate typescale-body-sm text-on-surface-variant">
              {{ bucket.bucket }} · {{ bucket.endpoint }}
            </p>
          </div>
          <MSwitch
            :model-value="bucket.enabled"
            :aria-label="`启用 ${bucket.name}`"
            @update:model-value="toggle(bucket)"
          />
        </div>

        <div class="space-y-1">
          <div class="flex justify-between typescale-body-sm text-on-surface-variant">
            <span>已用 {{ formatBytes(bucket.used_bytes) }}</span>
            <span>配额 {{ formatBytes(bucket.quota_bytes) }}</span>
          </div>
          <MProgressLinear :value="percent(bucket)" :aria-label="`${bucket.name} 容量使用`" />
        </div>

        <div class="flex justify-end gap-1">
          <MButton variant="text" size="s" icon="edit" @click="openEdit(bucket)">编辑</MButton>
          <MButton variant="text" size="s" icon="refresh" @click="recalculate(bucket)">
            重新校准
          </MButton>
        </div>
      </MCard>
    </div>

    <MDialog v-model:open="addOpen" size="lg" title="接入新的 R2 / S3 存储桶" icon="database">
      <form id="add-bucket-form" class="space-y-4" @submit.prevent="submitAdd">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <MTextField v-model="newBucket.id" label="唯一 ID" required placeholder="如 r2-friend-1" />
          <MTextField v-model="newBucket.name" label="备注名称" required placeholder="如 小王的 10G 桶" />
          <MTextField
            v-model.number="newBucket.quota_gb"
            label="配额（GB）"
            type="number"
            required
            supporting-text="R2 免费额度约 9.5GB"
          />
          <MTextField v-model="newBucket.bucket" label="Bucket 名称" required />
        </div>
        <MTextField
          v-model="newBucket.endpoint"
          label="Endpoint"
          required
          placeholder="https://<ACC>.r2.cloudflarestorage.com"
        />
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <MTextField v-model="newBucket.access_key_id" label="Access Key ID" required />
          <MTextField
            v-model="newBucket.secret_access_key"
            label="Secret Access Key"
            type="password"
            required
          />
        </div>
        <MBanner tone="neutral" icon="lock">
          密钥只会保存在服务端，前端不会回显 Secret Access Key。
        </MBanner>
      </form>

      <template #actions>
        <MButton variant="text" @click="addOpen = false">取消</MButton>
        <MButton type="submit" form="add-bucket-form" variant="filled" :loading="submitting">
          保存并启用
        </MButton>
      </template>
    </MDialog>

    <MDialog
      :open="!!editTarget"
      title="编辑存储桶"
      icon="edit"
      @update:open="editTarget = null"
    >
      <form id="edit-bucket-form" class="space-y-4" @submit.prevent="submitEdit">
        <MTextField v-model="editForm.name" label="备注名称" required />
        <MTextField v-model.number="editForm.quota_gb" label="配额（GB）" type="number" required />
      </form>

      <template #actions>
        <MButton variant="text" @click="editTarget = null">取消</MButton>
        <MButton type="submit" form="edit-bucket-form" variant="filled" :loading="submitting">
          保存
        </MButton>
      </template>
    </MDialog>
  </div>
</template>
