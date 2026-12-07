<script setup lang="ts">
import { ref, watch } from 'vue'
import { apiRequest } from '../api/client'
import { MBanner, MButton, MDialog, MRadioGroup, MTextarea } from '../m3'
import type { Material } from '../types'

const props = defineProps<{ material: Material | null }>()

const emit = defineEmits<{ close: []; submitted: [] }>()

const reasonType = ref('mismatch')
const detail = ref('')
const submitting = ref(false)
const error = ref('')

const reasons = [
  { value: 'mismatch', label: '内容与标题/专业不符' },
  { value: 'copyright', label: '侵权或未经授权转载' },
  { value: 'spam', label: '广告、引流或垃圾文件' },
  { value: 'illegal', label: '违法违规或不良内容' },
  { value: 'other', label: '其他问题' },
]

watch(
  () => props.material,
  (material) => {
    if (!material) return
    reasonType.value = 'mismatch'
    detail.value = ''
    error.value = ''
  },
)

async function submitReport() {
  if (!props.material) return
  submitting.value = true
  error.value = ''
  try {
    await apiRequest(`/api/materials/${props.material.id}/report`, {
      method: 'POST',
      body: JSON.stringify({ reason_type: reasonType.value, detail: detail.value }),
    })
    emit('submitted')
    emit('close')
  } catch (e) {
    error.value = (e as Error).message || '提交举报失败'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <MDialog :open="!!material" title="举报资料" icon="flag" @update:open="emit('close')">
    <div class="space-y-4">
      <div v-if="material" class="rounded-lg bg-surface-container-low p-4">
        <p class="typescale-title-sm text-on-surface">{{ material.title }}</p>
        <p class="mt-1 typescale-body-sm text-on-surface-variant">
          {{ material.major_name }} · {{ material.course_name }}
        </p>
      </div>

      <MRadioGroup v-model="reasonType" name="report-reason" :options="reasons" />

      <MTextarea
        v-model="detail"
        label="补充说明（可选）"
        :rows="3"
        placeholder="请简要说明具体问题，方便管理员核实..."
      />

      <MBanner v-if="error" tone="error">{{ error }}</MBanner>
    </div>

    <template #actions>
      <MButton variant="text" @click="emit('close')">取消</MButton>
      <MButton variant="filled" tone="error" :loading="submitting" @click="submitReport">
        提交举报
      </MButton>
    </template>
  </MDialog>
</template>
