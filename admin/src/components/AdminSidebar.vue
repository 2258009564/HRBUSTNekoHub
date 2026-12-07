<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { MIcon } from '../m3'

withDefaults(defineProps<{ inDrawer?: boolean }>(), { inDrawer: false })
const emit = defineEmits<{ navigate: [] }>()

const route = useRoute()
const router = useRouter()

const navItems = [
  { value: 'reports', label: '举报审核', icon: 'flag' },
  { value: 'materials', label: '资料管理', icon: 'description' },
  { value: 'users', label: '用户', icon: 'group' },
  { value: 'buckets', label: '存储池', icon: 'database' },
  { value: 'courses', label: '课程导入', icon: 'school' },
]

const current = computed(() => (route.name as string) ?? 'reports')

function navigate(value: string) {
  emit('navigate')
  router.push({ name: value })
}
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col">
    <div
      v-if="!inDrawer"
      class="flex h-16 shrink-0 items-center border-b border-outline-variant/40 px-4"
    >
      <RouterLink
        to="/reports"
        class="flex min-w-0 items-center gap-2.5 rounded-full pr-2"
      >
        <img
          src="/hrbustnekohub.png"
          alt="HRBUSTNekoHub Admin"
          class="h-9 w-9 shrink-0 rounded-xl object-cover"
        />
        <span class="truncate typescale-title-md text-on-surface">管理员</span>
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
      class="border-t border-outline-variant/40 px-4 py-3 typescale-body-sm text-on-surface-variant"
    >
      HRBUSTNekoHub · 独立管理控制台
    </div>
  </div>
</template>
