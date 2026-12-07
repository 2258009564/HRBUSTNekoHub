<script setup lang="ts">
import { computed, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import AppSidebar from './components/AppSidebar.vue'
import UploadDialog from './components/UploadDialog.vue'
import {
  MAvatar,
  MButton,
  MIcon,
  MIconButton,
  MNavigationDrawer,
  MSnackbarHost,
  MThemeToggle,
  MTooltip,
  MTopAppBar,
  useSnackbar,
} from './m3'
import { STATE_LAYER } from './m3/tones'
import { useAuthStore } from './stores/auth'
import { useCatalogStore } from './stores/catalog'

const auth = useAuthStore()
const catalog = useCatalogStore()
const snackbar = useSnackbar()
const router = useRouter()
const route = useRoute()

const showSidebar = computed(() => route.name === 'home')
const isProfile = computed(() => route.name === 'profile')

const currentCollege = computed(() => {
  if (route.name === 'home' && typeof route.query.college === 'string' && route.query.college) {
    return route.query.college
  }
  return auth.user?.college || ''
})
const currentMajorId = computed(() => {
  if (route.name === 'home' && route.query.major) {
    return Number(route.query.major)
  }
  return auth.user?.major_id ?? null
})
const currentGrade = computed(() => {
  if (route.name === 'home' && route.query.grade !== undefined && route.query.grade !== '') {
    const parsed = Number(route.query.grade)
    if (!Number.isNaN(parsed) && parsed >= 0 && parsed <= 4) return parsed
  }
  if (auth.user?.grade && auth.user.grade >= 1 && auth.user.grade <= 4) {
    return auth.user.grade
  }
  return 1
})

watch(
  [() => auth.user?.major_id, () => auth.user?.college, () => catalog.majorsLoaded],
  ([majorId, college, loaded]) => {
    if (!loaded) return
    const matched = majorId ? catalog.majors.find((item) => item.id === majorId) : undefined
    const targetCollege = matched?.college || college
    if (targetCollege) {
      catalog.syncUserCollege(targetCollege)
    }
  },
  { immediate: true },
)

async function handleOpenUpload() {
  if (!auth.isLoggedIn) {
    router.push({ path: '/auth', query: { redirect: route.fullPath } })
    return
  }
  if (!auth.canUpload) {
    snackbar.show(
      auth.user?.is_banned
        ? '你的账号已被禁言，无法上传资料，但仍可正常下载'
        : '上传资料需要先完成账号认证，请联系管理员为你认证',
    )
    return
  }
  await catalog.loadMajors()
  catalog.uploadOpen = true
}

watch(
  () => catalog.uploadRequestSeq,
  () => {
    handleOpenUpload()
  },
)
</script>

<template>
  <div class="flex min-h-dvh w-full bg-surface text-on-surface">
    <a
      href="#main-content"
      class="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:rounded-full focus:bg-primary focus:px-4 focus:py-2 focus:typescale-label-lg focus:text-on-primary"
    >
      跳转到主要内容
    </a>

    <aside
      v-if="showSidebar"
      aria-label="侧栏专业目录"
      :aria-hidden="catalog.sidebarCollapsed || undefined"
      :inert="catalog.sidebarCollapsed || undefined"
      :class="[
        'sticky top-0 hidden h-dvh shrink-0 overflow-hidden bg-surface-container-low md:block',
        'transition-[width,opacity,border-color] spring-spatial-default',
        catalog.sidebarCollapsed
          ? 'pointer-events-none w-0 border-r-0 opacity-0'
          : 'w-72 border-r border-outline-variant/40 opacity-100 xl:w-80',
      ]"
    >
      <div
        :class="[
          'flex h-full w-72 flex-col transition-transform spring-spatial-default xl:w-80',
          catalog.sidebarCollapsed ? '-translate-x-4' : 'translate-x-0',
        ]"
      >
        <AppSidebar />
      </div>
    </aside>

    <div class="flex min-h-dvh min-w-0 flex-1 flex-col">
      <MTopAppBar full-width class="border-b border-outline-variant/40">
        <template #leading>
          <button
            v-if="showSidebar"
            type="button"
            :class="[
              'inline-flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-full text-on-surface-variant select-none sm:h-10 sm:w-10 md:hidden',
              'transition-colors spring-effects-fast',
              STATE_LAYER,
              'after:rounded-full',
            ]"
            aria-label="打开专业目录"
            :aria-expanded="catalog.drawerOpen"
            @click="catalog.drawerOpen = true"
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

          <span v-if="showSidebar" class="hidden md:inline-flex">
            <button
              type="button"
              :class="[
                'group inline-flex h-10 w-10 shrink-0 cursor-pointer items-center justify-center rounded-full text-on-surface-variant select-none',
                'transition-colors spring-effects-fast',
                STATE_LAYER,
                'after:rounded-full',
              ]"
              :aria-label="catalog.sidebarCollapsed ? '展开侧栏' : '收起侧栏'"
              :aria-expanded="!catalog.sidebarCollapsed"
              @click="catalog.sidebarCollapsed = !catalog.sidebarCollapsed"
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
                    catalog.sidebarCollapsed ? 'scale-x-100' : 'scale-x-[0.75]',
                  ]"
                />
              </svg>
            </button>
          </span>

          <RouterLink
            v-if="!showSidebar"
            to="/"
            class="flex min-w-0 items-center gap-2 rounded-full sm:gap-2.5 sm:pr-2"
          >
            <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-primary text-on-primary sm:h-9 sm:w-9">
              <MIcon name="menu_book" :size="18" :filled="true" />
            </span>
            <span class="truncate typescale-title-sm text-on-surface sm:typescale-title-md">
              理工猫娘聚集地
            </span>
          </RouterLink>

          <template v-else>
            <span class="min-w-0 md:hidden">
              <RouterLink
                to="/"
                class="flex min-w-0 items-center gap-2 rounded-full"
              >
                <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-primary text-on-primary">
                  <MIcon name="menu_book" :size="18" :filled="true" />
                </span>
                <span class="truncate typescale-title-sm text-on-surface">
                  理工猫娘聚集地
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
                  v-if="catalog.sidebarCollapsed"
                  to="/"
                  class="flex min-w-0 items-center gap-2.5 rounded-full pr-2"
                >
                  <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-primary text-on-primary">
                    <MIcon name="menu_book" :size="20" :filled="true" />
                  </span>
                  <span class="truncate typescale-title-md text-on-surface">
                    理工猫娘聚集地
                  </span>
                </RouterLink>
              </Transition>
            </span>
          </template>
        </template>

        <template #trailing>
          <span class="hidden sm:inline-flex">
            <MButton
              variant="filled"
              size="s"
              icon="upload"
              @click="handleOpenUpload"
            >
              上传资料
            </MButton>
          </span>
          <MTooltip text="上传资料" placement="bottom" class="sm:hidden">
            <MIconButton
              variant="filled"
              size="xs"
              icon="upload"
              aria-label="上传资料"
              @click="handleOpenUpload"
            />
          </MTooltip>

          <RouterLink
            v-if="auth.isLoggedIn && auth.user"
            to="/profile"
            :aria-current="isProfile ? 'page' : undefined"
            aria-label="个人资料"
            :class="[
              'inline-flex h-8 w-8 shrink-0 items-center justify-center gap-2 rounded-full transition-colors spring-effects-fast sm:h-10 sm:w-auto sm:justify-start sm:pr-3.5 sm:pl-1',
              isProfile
                ? 'bg-secondary-container text-on-secondary-container'
                : 'bg-surface-container-high/70 text-on-surface hover:bg-on-surface/8',
            ]"
          >
            <MAvatar :name="auth.user.nickname" size="s" />
            <span class="hidden typescale-label-lg sm:inline">个人资料</span>
          </RouterLink>

          <template v-else>
            <span class="hidden sm:inline-flex">
              <MButton
                :variant="isProfile ? 'tonal' : 'outlined'"
                size="s"
                icon="person"
                :aria-current="isProfile ? 'page' : undefined"
                @click="router.push('/profile')"
              >
                个人资料
              </MButton>
            </span>
            <MTooltip text="个人资料" placement="bottom" class="sm:hidden">
              <MIconButton
                :variant="isProfile ? 'tonal' : 'outlined'"
                size="xs"
                icon="person"
                :selected="isProfile"
                aria-label="个人资料"
                :aria-current="isProfile ? 'page' : undefined"
                @click="router.push('/profile')"
              />
            </MTooltip>
          </template>

          <span class="sm:hidden">
            <MThemeToggle size="xs" />
          </span>
          <span class="hidden sm:inline-flex">
            <MThemeToggle size="s" />
          </span>

          <template v-if="!auth.isLoggedIn && route.name !== 'auth'">
            <span class="hidden sm:inline-flex">
              <MButton
                variant="tonal"
                size="s"
                @click="router.push('/auth')"
              >
                登录 / 注册
              </MButton>
            </span>
            <span class="sm:hidden">
              <MButton
                variant="tonal"
                size="xs"
                class="px-2.5"
                @click="router.push('/auth')"
              >
                登录
              </MButton>
            </span>
          </template>
        </template>
      </MTopAppBar>

      <main id="main-content" tabindex="-1" class="min-w-0 flex-1 outline-none">
        <RouterView />
      </main>

      <footer
        :class="[
          'border-t border-outline-variant/40 bg-surface-container-low px-4 py-5 text-center typescale-body-sm text-on-surface-variant',
          showSidebar && !catalog.sidebarCollapsed ? 'md:hidden' : '',
        ]"
      >
        理工猫娘聚集地 · 哈尔滨理工大学同学互助资料共享平台 · 仅用于学习交流，请勿上传涉密或侵权内容
      </footer>
    </div>

    <MNavigationDrawer v-if="showSidebar" v-model:open="catalog.drawerOpen" aria-label="专业目录">
      <template #header>
        <RouterLink
          to="/"
          class="flex min-w-0 items-center gap-2.5 rounded-full pr-2"
          @click="catalog.drawerOpen = false"
        >
          <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-primary text-on-primary">
            <MIcon name="menu_book" :size="20" :filled="true" />
          </span>
          <span class="truncate typescale-title-md text-on-surface">理工猫娘聚集地</span>
        </RouterLink>
      </template>

      <AppSidebar in-drawer />
    </MNavigationDrawer>

    <UploadDialog
      v-model:open="catalog.uploadOpen"
      :majors="catalog.majors"
      :default-college="currentCollege"
      :default-major-id="currentMajorId"
      :default-grade="currentGrade"
      @uploaded="catalog.notifyUploaded()"
      @major-added="catalog.addMajor($event)"
    />

    <MSnackbarHost />
  </div>
</template>
