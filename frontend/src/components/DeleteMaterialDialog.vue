<script setup lang="ts">
import { ref, watch } from 'vue'
import { apiRequest } from '../api/client'
import { MBanner, MButton, MDialog, useSnackbar } from '../m3'
import { useCatalogStore } from '../stores/catalog'
import type { Material } from '../types'
import { formatBytes, gradeLabel } from '../utils/format'

const props = defineProps<{
  material: Material | null
}>()

const emit = defineEmits<{
  close: []
  deleted: [id: number]
}>()

const snackbar = useSnackbar()
const catalog = useCatalogStore()

const deleting = ref(false)
const error = ref('')

watch(
  () => props.material,
  () => {
    error.value = ''
    deleting.value = false
  },
)

function requestClose() {
  if (deleting.value) return
  emit('close')
}

async function confirmDelete() {
  if (!props.material || deleting.value) return
  deleting.value = true
  error.value = ''
  const targetId = props.material.id
  try {
    await apiRequest(`/api/materials/${targetId}`, { method: 'DELETE' })
    snackbar.show('已删除该资料')
    catalog.notifyUploaded()
    emit('deleted', targetId)
    emit('close')
  } catch (e) {
    error.value = (e as Error).message || '删除失败，请稍后重试'
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <MDialog
    :open="!!material"
    size="sm"
    title="确认删除资料"
    icon="delete"
    :dismissible="!deleting"
    @update:open="!$event && requestClose()"
  >
    <div v-if="material" class="space-y-3">
      <p class="typescale-body-md text-on-surface">
        确定要删除 <span class="font-medium">{{ material.title }}</span> 吗？
      </p>
      <div class="rounded-xl bg-surface-container-low px-3.5 py-2.5 typescale-body-sm text-on-surface-variant">
        <p class="truncate text-on-surface">{{ material.file_name }}</p>
        <p class="mt-0.5">
          {{ material.major_name }} · {{ gradeLabel(material.grade) }} · {{ material.course_name }} ·
          {{ formatBytes(material.file_size) }}
        </p>
      </div>
      <p class="typescale-body-sm text-on-surface-variant">
        删除后将同步清理云端文件与目录记录，且无法恢复。
      </p>
      <MBanner v-if="error" tone="error">{{ error }}</MBanner>
    </div>

    <template #actions>
      <MButton variant="text" :disabled="deleting" @click="requestClose">取消</MButton>
      <MButton variant="filled" tone="error" icon="delete" :loading="deleting" @click="confirmDelete">
        确认删除
      </MButton>
    </template>
  </MDialog>
</template>
