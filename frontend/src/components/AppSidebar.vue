<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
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
      if (key === 'college' || key === 'major' || key === 'course' || key === 'collection' || key === 'page') continue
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
      if (key === 'page' || key === 'course' || key === 'collection') continue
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
      class="flex h-16 shrink-0 items-center px-4"
    >
      <RouterLink
        to="/"
        class="flex min-w-0 items-end gap-2.5 rounded-xl pr-2"
      >
        <picture class="shrink-0">
          <source srcset="/hrbustnekohub.webp" type="image/webp" />
          <img
            src="/hrbustnekohub.png"
            alt="HRBUSTNekoHub"
            width="192"
            height="192"
            class="h-9 w-9 shrink-0 rounded-xl object-contain"
          />
        </picture>
        <span class="truncate font-neko text-[32px] leading-none text-primary">
          喵喵枢纽
        </span>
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
    </div>
  </div>
</template>
