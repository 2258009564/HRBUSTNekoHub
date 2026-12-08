<script setup lang="ts">
import { computed } from 'vue'
import {
  PRIVACY_POLICY_SECTIONS,
  PRIVACY_POLICY_UPDATED_AT,
  PRIVACY_POLICY_VERSION,
  TERMS_OF_SERVICE_SECTIONS,
  type OpenSourceLicenseItem,
} from '../data/legal'
import { MButton, MDialog, MTag } from '../m3'

export type LegalDocKind = 'privacy' | 'terms' | 'license'

const props = defineProps<{
  open: boolean
  kind: LegalDocKind
  license?: OpenSourceLicenseItem | null
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
}>()

const dialogTitle = computed(() => {
  if (props.kind === 'privacy') return '隐私协议'
  if (props.kind === 'terms') return '用户协议与版权声明'
  return props.license?.name || '开源许可详情'
})

const dialogIcon = computed(() => {
  if (props.kind === 'privacy') return 'shield'
  return 'description'
})
</script>

<template>
  <MDialog
    :open="open"
    size="lg"
    :title="dialogTitle"
    :icon="dialogIcon"
    @update:open="emit('update:open', $event)"
  >
    <div v-if="kind === 'privacy'" class="space-y-4">
      <div class="flex flex-wrap items-center gap-2 rounded-xl bg-surface-container-low px-3.5 py-2.5">
        <MTag :label="`版本 v${PRIVACY_POLICY_VERSION}`" tone="primary" />
        <span class="typescale-body-sm text-on-surface-variant">
          更新日期：{{ PRIVACY_POLICY_UPDATED_AT }}
        </span>
      </div>

      <div class="max-h-[58dvh] space-y-4 overflow-y-auto pr-1">
        <section v-for="section in PRIVACY_POLICY_SECTIONS" :key="section.title" class="space-y-2">
          <h3 class="typescale-title-sm font-semibold text-on-surface">{{ section.title }}</h3>
          <ul class="list-disc space-y-1.5 pl-5 typescale-body-sm text-on-surface-variant">
            <li v-for="item in section.items" :key="item">{{ item }}</li>
          </ul>
        </section>
      </div>
    </div>

    <div v-else-if="kind === 'terms'" class="space-y-4">
      <div class="max-h-[58dvh] space-y-4 overflow-y-auto pr-1">
        <section v-for="section in TERMS_OF_SERVICE_SECTIONS" :key="section.title" class="space-y-2">
          <h3 class="typescale-title-sm font-semibold text-on-surface">{{ section.title }}</h3>
          <ul class="list-disc space-y-1.5 pl-5 typescale-body-sm text-on-surface-variant">
            <li v-for="item in section.items" :key="item">{{ item }}</li>
          </ul>
        </section>
      </div>
    </div>

    <div v-else-if="kind === 'license' && license" class="space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-surface-container-low px-3.5 py-2.5">
        <div class="flex flex-wrap items-center gap-2">
          <MTag :label="license.license" tone="primary" />
          <span class="typescale-body-sm text-on-surface-variant">
            Copyright (c) {{ license.copyright }}
          </span>
        </div>
        <a
          :href="license.repoUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex items-center gap-1 typescale-label-md font-medium text-primary hover:underline"
        >
          <span>查看仓库</span>
        </a>
      </div>

      <p class="typescale-body-sm text-on-surface-variant">
        {{ license.description }}
      </p>

      <pre class="max-h-[50dvh] overflow-auto whitespace-pre-wrap break-words rounded-xl border border-outline-variant bg-surface-container-low p-4 font-mono typescale-body-sm text-on-surface">{{ license.licenseText }}</pre>
    </div>

    <template #actions>
      <MButton variant="filled" @click="emit('update:open', false)">我已知晓</MButton>
    </template>
  </MDialog>
</template>
