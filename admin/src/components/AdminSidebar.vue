<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { MIcon, type MNavItem } from '../m3'

withDefaults(defineProps<{ inDrawer?: boolean }>(), { inDrawer: false })
const emit = defineEmits<{ navigate: [] }>()

const route = useRoute()
const router = useRouter()

const navItems: MNavItem[] = [
  { value: 'dashboard', label: '概览看板', icon: 'dashboard' },
  { value: 'reports', label: '举报审核', icon: 'flag' },
  { value: 'moderation', label: '审核与隐藏', icon: 'visibility_off' },
  { value: 'audit-logs', label: '审计日志', icon: 'history' },
  { value: 'featured', label: '精选管理', icon: 'workspace_premium' },
  { value: 'announcements', label: '公告与站内信', icon: 'campaign' },
  { value: 'materials', label: '资料管理', icon: 'description' },
  { value: 'users', label: '用户', icon: 'group' },
  { value: 'buckets', label: '存储池', icon: 'database' },
  { value: 'courses', label: '课程与共享', icon: 'school' },
]

const current = computed(() => (route.name as string) ?? 'dashboard')

function navigate(value: string) {
  emit('navigate')
  router.push({ name: value })
}
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col">
    <div
      v-if="!inDrawer"
      class="flex h-16 shrink-0 items-center px-4"
    >
      <RouterLink
        to="/dashboard"
        class="flex min-w-0 items-end gap-2.5 rounded-xl pr-2"
      >
        <picture class="shrink-0">
          <source srcset="/hrbustnekohub.webp" type="image/webp" />
          <img
            src="/hrbustnekohub.png"
            alt="HRBUSTNekoHub Admin"
            width="192"
            height="192"
            class="h-9 w-9 shrink-0 rounded-xl object-contain"
          />
        </picture>
        <span class="truncate font-neko text-[20px] leading-none pb-0.5 text-primary">管理员</span>
      </RouterLink>
    </div>

    <nav aria-label="管理导航" class="flex min-h-0 flex-1 flex-col gap-1 px-3 pt-3">
      <button
        v-for="item in navItems"
        :key="item.value"
        type="button"
        :aria-current="current === item.value ? 'page' : undefined"
        :class="[
          'flex w-full cursor-pointer items-center gap-3 rounded-full px-3.5 py-2.5 text-left typescale-label-lg transition-colors spring-effects-fast',
          current === item.value
            ? 'bg-secondary-container text-on-secondary-container'
            : 'text-on-surface-variant hover:bg-on-surface/8 hover:text-on-surface',
        ]"
        @click="navigate(item.value)"
      >
        <MIcon :name="item.icon" :size="20" :filled="current === item.value" />
        <span class="truncate">{{ item.label }}</span>
      </button>
    </nav>

    <div
      v-if="!inDrawer"
      class="px-4 py-3 typescale-body-sm text-on-surface-variant"
    >
      HRBUSTNekoHub · 独立管理控制台
    </div>
  </div>
</template>
