<script setup lang="ts">
import { ref, watch } from 'vue'
import {
  PROJECT_LICENSE,
  THIRD_PARTY_LICENSES,
  type OpenSourceLicenseItem,
} from '../data/legal'
import { MButton, MDialog, MIcon, MIconButton, MTag } from '../m3'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
}>()

const selectedItem = ref<OpenSourceLicenseItem | null>(null)

watch(
  () => props.open,
  (open) => {
    if (!open) selectedItem.value = null
  },
)
</script>

<template>
  <MDialog
    :open="open"
    size="lg"
    :title="selectedItem ? selectedItem.name : '开源许可'"
    icon="description"
    @update:open="emit('update:open', $event)"
  >
    <div v-if="selectedItem" class="space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-surface-container-low px-3.5 py-2.5">
        <div class="flex flex-wrap items-center gap-2">
          <span class="sm:hidden">
            <MIconButton
              icon="arrow_back"
              size="xs"
              aria-label="返回列表"
              @click="selectedItem = null"
            />
          </span>
          <span class="hidden sm:inline-flex">
            <MButton variant="text" size="xs" icon="arrow_back" @click="selectedItem = null">
              返回列表
            </MButton>
          </span>
          <MTag :label="selectedItem.license" tone="primary" />
          <span class="typescale-body-sm text-on-surface-variant">
            Copyright (c) {{ selectedItem.copyright }}
          </span>
        </div>
        <a
          :href="selectedItem.repoUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex items-center gap-1 typescale-label-md font-medium text-primary hover:underline"
        >
          <span>查看仓库</span>
          <MIcon name="open_in_new" :size="15" />
        </a>
      </div>

      <p class="typescale-body-sm text-on-surface-variant">
        {{ selectedItem.description }}
      </p>

      <pre class="max-h-[48dvh] overflow-auto whitespace-pre-wrap break-words rounded-xl border border-outline-variant bg-surface-container-low p-4 font-mono typescale-body-sm text-on-surface">{{ selectedItem.licenseText }}</pre>
    </div>

    <div v-else class="space-y-4">
      <button
        type="button"
        class="flex w-full cursor-pointer items-center justify-between gap-3 rounded-2xl border border-primary/30 bg-primary-container/25 px-4 py-3 text-left transition-colors spring-effects-fast hover:bg-primary-container/40"
        @click="selectedItem = PROJECT_LICENSE"
      >
        <div class="min-w-0 space-y-0.5">
          <div class="flex items-center gap-2">
            <span class="typescale-title-sm font-semibold text-on-surface">{{ PROJECT_LICENSE.name }}</span>
            <MTag :label="PROJECT_LICENSE.license" tone="primary" />
          </div>
          <p class="truncate typescale-body-sm text-on-surface-variant">
            Copyright (c) {{ PROJECT_LICENSE.copyright }} · 点击查看完整 MIT 许可原文
          </p>
        </div>
        <MIcon name="chevron_right" :size="18" class="shrink-0 text-on-surface-variant" />
      </button>

      <div class="max-h-[52dvh] space-y-2 overflow-y-auto pr-1">
        <button
          v-for="item in THIRD_PARTY_LICENSES"
          :key="item.id"
          type="button"
          class="flex w-full cursor-pointer items-center justify-between gap-3 rounded-2xl border border-outline-variant/60 bg-surface-container-low px-3.5 py-2.5 text-left transition-colors spring-effects-fast hover:border-primary/40 hover:bg-surface-container"
          @click="selectedItem = item"
        >
          <div class="min-w-0">
            <p class="truncate typescale-label-lg font-medium text-on-surface">{{ item.name }}</p>
            <p class="truncate typescale-body-sm text-on-surface-variant">{{ item.description }}</p>
          </div>
          <div class="flex shrink-0 items-center gap-1.5">
            <MTag :label="item.license" tone="neutral" />
            <MIcon name="chevron_right" :size="16" class="text-on-surface-variant" />
          </div>
        </button>
      </div>
    </div>

    <template #actions>
      <MButton v-if="selectedItem" variant="text" @click="selectedItem = null">返回列表</MButton>
      <MButton variant="filled" @click="emit('update:open', false)">关闭</MButton>
    </template>
  </MDialog>
</template>
