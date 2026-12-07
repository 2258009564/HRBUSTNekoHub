<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { RouterView, useRoute, useRouter } from 'vue-router'
import {
  MAvatar,
  MBreadcrumb,
  MIcon,
  MMenu,
  MMenuItem,
  MNavigationBar,
  MNavigationRail,
  MThemeToggle,
  MTopAppBar,
} from '../m3'
import { useAdminAuthStore } from '../stores/auth'

const route = useRoute()
const router = useRouter()
const auth = useAdminAuthStore()

const navItems = [
  { value: 'reports', label: '举报审核', icon: 'flag' },
  { value: 'materials', label: '资料管理', icon: 'description' },
  { value: 'users', label: '用户', icon: 'group' },
  { value: 'buckets', label: '存储池', icon: 'database' },
  { value: 'courses', label: '课程导入', icon: 'school' },
]

const expanded = ref(false)
let mql: MediaQueryList | undefined

function onMediaChange(event: MediaQueryListEvent) {
  expanded.value = event.matches
}

onMounted(() => {
  mql = window.matchMedia('(min-width: 1200px)')
  expanded.value = mql.matches
  mql.addEventListener('change', onMediaChange)
})

onUnmounted(() => mql?.removeEventListener('change', onMediaChange))

const current = computed(() => (route.name as string) ?? 'reports')

const crumbs = computed(() => [
  { label: '管理控制台', to: '/reports' },
  { label: (route.meta.title as string) ?? '概览' },
])

function navigate(value: string) {
  router.push({ name: value })
}

function handleLogout() {
  auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <div class="flex min-h-dvh bg-surface text-on-surface">
    <MNavigationRail
      :model-value="current"
      :items="navItems"
      :expanded="expanded"
      class="hidden sm:flex"
      @update:model-value="navigate"
    />

    <div class="flex min-w-0 flex-1 flex-col">
      <MTopAppBar :title="(route.meta.title as string) ?? '管理控制台'">
        <template #leading>
          <span class="flex items-center gap-3 pr-2">
            <span class="flex h-10 w-10 items-center justify-center rounded-xl bg-primary text-on-primary">
              <MIcon name="shield" :size="22" :filled="true" />
            </span>
            <span class="hidden flex-col sm:flex">
              <span class="typescale-title-md text-on-surface">HRBUSTNekoHub Admin</span>
              <span class="typescale-body-sm text-on-surface-variant">独立管理控制台</span>
            </span>
          </span>
        </template>

        <template #trailing>
          <MThemeToggle />

          <MMenu v-if="auth.user" align="end" aria-label="管理员菜单">
            <template #trigger="{ toggle, open }">
              <button
                type="button"
                class="flex items-center gap-2 rounded-full p-1 transition-colors spring-effects-fast hover:bg-on-surface/8"
                :aria-expanded="open"
                aria-label="管理员菜单"
                @click="toggle"
              >
                <MAvatar :name="auth.user.nickname" size="s" />
                <span class="hidden max-w-[140px] truncate typescale-label-lg text-on-surface lg:inline">
                  {{ auth.user.nickname }}
                </span>
              </button>
            </template>

            <MMenuItem :label="auth.user.email" icon="mail" disabled />
            <MMenuItem label="退出登录" icon="logout" destructive @select="handleLogout" />
          </MMenu>
        </template>
      </MTopAppBar>

      <div class="px-4 pt-4 sm:px-6">
        <MBreadcrumb :items="crumbs" />
      </div>

      <main class="min-w-0 flex-1 px-4 py-4 pb-24 sm:px-6 sm:pb-8">
        <RouterView />
      </main>
    </div>

    <MNavigationBar
      :model-value="current"
      :items="navItems"
      class="sm:hidden"
      @update:model-value="navigate"
    />
  </div>
</template>
