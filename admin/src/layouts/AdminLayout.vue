<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { resolveApiUrl } from '../api/client'
import AdminSidebar from '../components/AdminSidebar.vue'
import {
  MAvatar,
  MBreadcrumb,
  MMenu,
  MMenuItem,
  MNavigationDrawer,
  MStatusPill,
  MThemeToggle,
  MTopAppBar,
} from '../m3'
import { STATE_LAYER } from '../m3/tones'
import { useAdminAuthStore } from '../stores/auth'

const route = useRoute()
const router = useRouter()
const auth = useAdminAuthStore()

const sidebarCollapsed = ref(false)
const drawerOpen = ref(false)

const crumbs = computed(() => [
  { label: '管理控制台', to: '/dashboard' },
  { label: (route.meta.title as string) ?? '概览' },
])

function handleLogout() {
  auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <div class="flex min-h-dvh w-full bg-surface text-on-surface">
    <aside
      aria-label="管理端侧栏导航"
      :aria-hidden="sidebarCollapsed || undefined"
      :inert="sidebarCollapsed || undefined"
      :class="[
        'sticky top-0 hidden h-dvh shrink-0 overflow-hidden rounded-tr-3xl rounded-br-3xl bg-surface-container-low md:block',
        'transition-[width,opacity,border-color] spring-spatial-default',
        sidebarCollapsed
          ? 'pointer-events-none w-0 border-r-0 opacity-0'
          : 'w-64 border-r border-outline-variant/30 opacity-100 xl:w-72',
      ]"
    >
      <div
        :class="[
          'flex h-full w-64 flex-col transition-transform spring-spatial-default xl:w-72',
          sidebarCollapsed ? '-translate-x-4' : 'translate-x-0',
        ]"
      >
        <AdminSidebar />
      </div>
    </aside>

    <div class="flex min-h-dvh min-w-0 flex-1 flex-col">
      <MTopAppBar
        full-width
        :title="(route.meta.title as string) ?? '管理控制台'"
      >
        <template #leading>
          <button
            type="button"
            :class="[
              'inline-flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-full text-on-surface-variant select-none sm:h-10 sm:w-10 md:hidden',
              'transition-colors spring-effects-fast',
              STATE_LAYER,
              'after:rounded-full',
            ]"
            aria-label="打开管理菜单"
            :aria-expanded="drawerOpen"
            @click="drawerOpen = true"
          >
            <svg
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              aria-hidden="true"
            >
              <line x1="4" y1="8.5" x2="20" y2="8.5" />
              <line x1="4" y1="15.5" x2="14" y2="15.5" />
            </svg>
          </button>

          <span class="hidden md:inline-flex">
            <button
              type="button"
              :class="[
                'group inline-flex h-10 w-10 shrink-0 cursor-pointer items-center justify-center rounded-full text-on-surface-variant select-none',
                'transition-colors spring-effects-fast',
                STATE_LAYER,
                'after:rounded-full',
              ]"
              :aria-label="sidebarCollapsed ? '展开侧栏' : '收起侧栏'"
              :aria-expanded="!sidebarCollapsed"
              @click="sidebarCollapsed = !sidebarCollapsed"
            >
              <svg
                width="20"
                height="20"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                aria-hidden="true"
              >
                <line x1="4" y1="8.5" x2="20" y2="8.5" />
                <line
                  x1="4"
                  y1="15.5"
                  x2="16"
                  y2="15.5"
                  style="transform-origin: 4px 15.5px"
                  :class="[
                    'transition-transform spring-spatial-fast',
                    sidebarCollapsed ? 'scale-x-100' : 'scale-x-[0.75]',
                  ]"
                />
              </svg>
            </button>
          </span>

          <span class="block min-w-0 md:hidden">
            <RouterLink
              to="/dashboard"
              class="flex min-w-0 items-end gap-1.5 rounded-xl sm:gap-2"
            >
              <picture class="shrink-0">
                <source srcset="/hrbustnekohub.webp" type="image/webp" />
                <img
                  src="/hrbustnekohub.png"
                  alt="HRBUSTNekoHub Admin"
                  width="192"
                  height="192"
                  class="h-8 w-8 shrink-0 rounded-xl object-contain"
                />
              </picture>
              <span class="truncate font-neko text-[15px] leading-none pb-0.5 text-primary sm:text-[18px]">
                管理员
              </span>
            </RouterLink>
          </span>

          <span class="hidden min-w-0 md:inline-flex">
            <Transition
              enter-active-class="transition-[opacity,transform] spring-effects-default"
              enter-from-class="-translate-x-2 opacity-0"
              enter-to-class="translate-x-0 opacity-100"
              leave-active-class="transition-[opacity,transform] spring-effects-fast"
              leave-from-class="translate-x-0 opacity-100"
              leave-to-class="-translate-x-2 opacity-0"
            >
              <RouterLink
                v-if="sidebarCollapsed"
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
                <span class="truncate font-neko text-[20px] leading-none pb-0.5 text-primary">
                  管理员
                </span>
              </RouterLink>
            </Transition>
          </span>
        </template>

        <template #title>
          <span class="hidden truncate typescale-title-md text-on-surface sm:block">
            {{ (route.meta.title as string) ?? '管理控制台' }}
          </span>
        </template>

        <template #trailing>
          <span class="hidden sm:inline-flex">
            <MStatusPill is-admin />
          </span>

          <span class="sm:hidden">
            <MThemeToggle size="xs" />
          </span>
          <span class="hidden sm:inline-flex">
            <MThemeToggle size="s" />
          </span>

          <MMenu v-if="auth.user" align="end" aria-label="管理员菜单">
            <template #trigger="{ toggle, open }">
              <button
                type="button"
                class="inline-flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center gap-2 rounded-full bg-surface-container-high/70 text-on-surface transition-colors spring-effects-fast hover:bg-on-surface/8 sm:h-10 sm:w-auto sm:justify-start sm:pr-3.5 sm:pl-1"
                :aria-expanded="open"
                aria-label="管理员菜单"
                @click="toggle"
              >
                <MAvatar :src="resolveApiUrl(auth.user.avatar_url)" :name="auth.user.nickname" size="s" />
                <span class="hidden max-w-[140px] truncate typescale-label-lg text-on-surface sm:inline">
                  {{ auth.user.nickname }}
                </span>
              </button>
            </template>

            <MMenuItem :label="auth.user.email" icon="mail" disabled />
            <MMenuItem label="账户设置" icon="tune" @select="router.push({ name: 'account' })" />
            <MMenuItem label="退出登录" icon="logout" destructive @select="handleLogout" />
          </MMenu>
        </template>
      </MTopAppBar>

      <div class="px-4 pt-4 sm:px-6">
        <MBreadcrumb :items="crumbs" />
      </div>

      <main class="min-w-0 flex-1 px-4 py-4 pb-[max(1.5rem,env(safe-area-inset-bottom))] sm:px-6 sm:pb-8">
        <RouterView />
      </main>
    </div>

    <MNavigationDrawer v-model:open="drawerOpen" aria-label="管理导航">
      <template #header>
        <RouterLink
          to="/reports"
          class="flex min-w-0 items-end gap-2.5 rounded-xl pr-2"
          @click="drawerOpen = false"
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
      </template>

      <AdminSidebar in-drawer @navigate="drawerOpen = false" />
    </MNavigationDrawer>
  </div>
</template>
