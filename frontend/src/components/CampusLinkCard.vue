<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  MButton,
  MCard,
  MIcon,
  MIconButton,
  MTag,
  MTooltip,
  useSnackbar,
} from '../m3'
import type { CampusLinkItem } from '../data/campusLinks'

const props = defineProps<{
  item: CampusLinkItem
}>()

const snackbar = useSnackbar()
const faviconFailed = ref(false)

const hostname = computed(() => {
  try {
    return new URL(props.item.url).hostname
  } catch {
    return props.item.url
  }
})

function openLink() {
  window.open(props.item.url, '_blank', 'noopener,noreferrer')
}

async function copyLink() {
  try {
    await navigator.clipboard.writeText(props.item.url)
    snackbar.show('链接已复制到剪贴板')
  } catch {
    snackbar.error('复制失败，请手动复制链接')
  }
}
</script>

<template>
  <MCard
    variant="outlined"
    padding="md"
    class="cursor-pointer space-y-3 transition-shadow hover:border-primary/50"
    @click="openLink"
  >
    <!-- 顶部：图标 + 标题/来源 + 分类角标 -->
    <div class="flex items-start justify-between gap-2.5">
      <div class="flex min-w-0 flex-1 items-center gap-2.5">
        <span
          :class="[
            'flex h-10 w-10 shrink-0 items-center justify-center overflow-hidden rounded-xl',
            item.favicon && !faviconFailed
              ? 'border border-outline-variant/50 bg-white/95 p-1.5'
              : 'bg-primary/12 text-primary',
          ]"
        >
          <img
            v-if="item.favicon && !faviconFailed"
            :src="item.favicon"
            :alt="item.title"
            width="28"
            height="28"
            loading="lazy"
            class="h-full w-full rounded-lg object-contain"
            @error="faviconFailed = true"
          />
          <MIcon v-else :name="item.icon" :size="20" />
        </span>
        <div class="min-w-0 flex-1">
          <h2 class="line-clamp-2 typescale-title-md font-medium text-on-surface leading-snug">
            {{ item.title }}
          </h2>
          <p class="mt-0.5 truncate typescale-label-sm text-on-surface-variant">
            {{ item.source || hostname }}
          </p>
        </div>
      </div>

      <MTag
        v-if="item.badge"
        :label="item.badge"
        tone="primary"
        class="shrink-0"
      />
    </div>

    <!-- 简介 -->
    <p class="break-words typescale-body-md text-on-surface-variant leading-relaxed">
      {{ item.description }}
    </p>

    <!-- 标签 -->
    <div v-if="item.tags.length > 0" class="flex flex-wrap gap-1.5">
      <MTag
        v-for="tag in item.tags"
        :key="tag"
        :label="`# ${tag}`"
        tone="secondary"
      />
    </div>

    <!-- 底部操作栏 -->
    <div class="flex items-center justify-between gap-2 border-t border-outline-variant/40 pt-2.5">
      <div class="flex min-w-0 items-center gap-1.5 text-on-surface-variant">
        <MIcon name="link" :size="15" class="shrink-0 opacity-75" />
        <span class="truncate typescale-label-sm">{{ hostname }}</span>
      </div>

      <div class="flex shrink-0 items-center gap-1">
        <MTooltip text="复制链接" placement="top">
          <MIconButton
            icon="content_copy"
            size="s"
            aria-label="复制链接"
            @click.stop="copyLink"
          />
        </MTooltip>

        <MButton
          variant="tonal"
          size="xs"
          icon="open_in_new"
          @click.stop="openLink"
        >
          访问
        </MButton>
      </div>
    </div>
  </MCard>
</template>
