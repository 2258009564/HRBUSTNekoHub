<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { MIcon } from '../m3'
import { useAuthStore } from '../stores/auth'
import { useCatalogStore } from '../stores/catalog'
import type { Major } from '../types'
import CatalogPanel from './CatalogPanel.vue'

withDefaults(defineProps<{ inDrawer?: boolean }>(), { inDrawer: false })

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const catalog = useCatalogStore()

const isHome = computed(() => route.path === '/')

const selectedCollege = computed(() =>
  isHome.value && typeof route.query.college === 'string' ? route.query.college : '',
)
const selectedMajorId = computed(() =>
  isHome.value && route.query.major ? Number(route.query.major) : null,
)

function selectAll() {
  catalog.drawerOpen = false
  if (isHome.value) {
    const next: Record<string, string> = {}
    for (const [key, value] of Object.entries(route.query)) {
      if (key === 'college' || key === 'major' || key === 'page') continue
      if (typeof value === 'string' && value) next[key] = value
    }
    router.replace({ query: next })
  } else {
    router.push({ path: '/' })
  }
}

function selectMajor(major: Major) {
  catalog.expandCollege(major.college)
  catalog.drawerOpen = false
  if (isHome.value) {
    const next: Record<string, string> = {}
    for (const [key, value] of Object.entries(route.query)) {
      if (key === 'page') continue
      if (typeof value === 'string' && value) next[key] = value
    }
    next.college = major.college
    next.major = String(major.id)
    router.replace({ query: next })
  } else {
    router.push({ path: '/', query: { college: major.college, major: String(major.id) } })
  }
}

watch(
  selectedCollege,
  (college) => {
    if (college) catalog.expandCollege(college)
  },
  { immediate: true },
)

onMounted(() => {
  catalog.loadMajors()
})
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col">
    <div
      v-if="!inDrawer"
      class="flex h-16 shrink-0 items-center border-b border-outline-variant/40 px-4"
    >
      <RouterLink
        to="/"
        class="flex min-w-0 items-center gap-2.5 rounded-full pr-2"
      >
        <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-primary text-on-primary">
          <MIcon name="menu_book" :size="20" :filled="true" />
        </span>
        <span class="truncate typescale-title-md text-on-surface">理工猫娘聚集地</span>
      </RouterLink>
    </div>

    <div class="flex min-h-0 flex-1 flex-col pt-3">
      <CatalogPanel
        :majors="catalog.majors"
        :selected-college="selectedCollege"
        :selected-major-id="selectedMajorId"
        :user-major-id="auth.user?.major_id ?? null"
        :expanded="catalog.expanded"
        :loading="catalog.majorsLoading"
        @select-all="selectAll"
        @select-major="selectMajor"
        @toggle-college="catalog.toggleCollege"
      />

      <div
        v-if="!inDrawer"
        class="border-t border-outline-variant/40 px-4 py-3 typescale-body-sm text-on-surface-variant"
      >
        仅用于学习交流 · 请勿上传涉密或侵权内容
      </div>
    </div>
  </div>
</template>
