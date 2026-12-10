<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { MButton, MIcon, MSegmentedButton, MSkeleton } from '../m3'
import { useAuthStore } from '../stores/auth'
import { useCatalogStore } from '../stores/catalog'
import type { Major, MaterialCategory } from '../types'
import CatalogPanel from './CatalogPanel.vue'

const props = withDefaults(defineProps<{ inDrawer?: boolean }>(), { inDrawer: false })

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const catalog = useCatalogStore()

function navigateAfterDrawerClose(fn: () => void) {
  if (props.inDrawer && catalog.drawerOpen) {
    catalog.drawerOpen = false
    // 等待 MNavigationDrawer 的 useBackHandler 微任务清理完临时历史记录后再执行路由跳转，避免 popstate 撤销导航
    window.setTimeout(fn, 30)
  } else {
    catalog.drawerOpen = false
    fn()
  }
}

const isHome = computed(() => route.path === '/')
const isDynamicsRoute = computed(() => route.path.startsWith('/dynamics'))
const isLinksRoute = computed(() => route.path.startsWith('/links'))

function openDynamics() {
  navigateAfterDrawerClose(() => {
    if (route.path !== '/dynamics') {
      router.push('/dynamics')
    }
  })
}

function openLinks() {
  navigateAfterDrawerClose(() => {
    if (route.path !== '/links') {
      router.push('/links')
    }
  })
}

const categoryOptions: Array<{ value: MaterialCategory; label: string }> = [
  { value: 'course', label: '课程资料' },
  { value: 'major', label: '专业资料' },
]

const currentCategory = computed<MaterialCategory>(() => {
  if (isHome.value) {
    return route.query.category === 'major' ? 'major' : 'course'
  }
  return catalog.activeCategory
})

watch(
  () => [isHome.value, route.query.category] as const,
  ([home, cat]) => {
    if (home) {
      catalog.activeCategory = cat === 'major' ? 'major' : 'course'
    }
  },
  { immediate: true },
)

function switchCategory(next: string | number) {
  const cat: MaterialCategory = next === 'major' ? 'major' : 'course'
  catalog.activeCategory = cat
  if (isHome.value) {
    const query: Record<string, string> = {}
    for (const [key, value] of Object.entries(route.query)) {
      if (
        key === 'category' ||
        key === 'college' ||
        key === 'major' ||
        key === 'course' ||
        key === 'grade' ||
        key === 'collection' ||
        key === 'page'
      ) {
        continue
      }
      if (typeof value === 'string' && value) query[key] = value
    }
    if (cat === 'major') query.category = 'major'
    navigateAfterDrawerClose(() => {
      router.replace({ query })
    })
  } else {
    navigateAfterDrawerClose(() => {
      router.push({ path: '/', query: cat === 'major' ? { category: 'major' } : {} })
    })
  }
}

const selectedCollege = computed(() =>
  isHome.value && typeof route.query.college === 'string' ? route.query.college : '',
)
const selectedMajorId = computed(() =>
  isHome.value && route.query.major ? Number(route.query.major) : null,
)
const selectedCollectionId = computed(() =>
  isHome.value && route.query.collection ? Number(route.query.collection) : null,
)
const topicFilterText = ref('')
const filteredPublicCollections = computed(() => {
  const q = topicFilterText.value.trim().toLowerCase()
  if (!q) return catalog.publicCollections
  return catalog.publicCollections.filter(
    (c) => c.title.toLowerCase().includes(q) || (c.description && c.description.toLowerCase().includes(q)),
  )
})

function selectAllMajorMaterials() {
  navigateAfterDrawerClose(() => {
    if (isHome.value) {
      const query: Record<string, string> = {}
      for (const [key, value] of Object.entries(route.query)) {
        if (key === 'collection' || key === 'page') continue
        if (typeof value === 'string' && value) query[key] = value
      }
      query.category = 'major'
      router.replace({ query })
    } else {
      router.push({ path: '/', query: { category: 'major' } })
    }
  })
}

function selectPublicCollection(colId: number) {
  navigateAfterDrawerClose(() => {
    if (isHome.value) {
      const query: Record<string, string> = {}
      for (const [key, value] of Object.entries(route.query)) {
        if (key === 'page' || key === 'college' || key === 'major' || key === 'course' || key === 'grade') continue
        if (typeof value === 'string' && value) query[key] = value
      }
      query.category = 'major'
      query.collection = String(colId)
      router.replace({ query })
    } else {
      router.push({ path: '/', query: { category: 'major', collection: String(colId) } })
    }
  })
}

function selectAll() {
  navigateAfterDrawerClose(() => {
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
  })
}

function selectMajor(major: Major) {
  catalog.expandCollege(major.college)
  navigateAfterDrawerClose(() => {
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
  })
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
  catalog.loadPublicCollections()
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
            alt="理工猫咖"
            width="192"
            height="192"
            class="h-9 w-9 shrink-0 rounded-xl object-contain"
          />
        </picture>
        <span class="truncate font-neko text-[32px] leading-none text-primary">
          理工猫咖
        </span>
      </RouterLink>
    </div>

    <div class="px-3 pt-2">
      <button
        type="button"
        :aria-current="isDynamicsRoute ? 'page' : undefined"
        :class="[
          'mb-2 flex min-h-10 w-full cursor-pointer items-center gap-2.5 rounded-full px-3.5 py-2 text-left transition-colors spring-effects-fast',
          isDynamicsRoute
            ? 'bg-secondary-container font-medium text-on-secondary-container'
            : 'text-on-surface-variant hover:bg-on-surface/8 hover:text-on-surface',
        ]"
        @click="openDynamics"
      >
        <MIcon name="dynamic_feed" :size="20" :class="isDynamicsRoute ? 'text-primary' : ''" />
        <span class="min-w-0 flex-1 truncate typescale-label-lg">校园动态</span>
        <MIcon name="chevron_right" :size="18" class="opacity-60" />
      </button>

      <button
        type="button"
        :aria-current="isLinksRoute ? 'page' : undefined"
        :class="[
          'mb-2 flex min-h-10 w-full cursor-pointer items-center gap-2.5 rounded-full px-3.5 py-2 text-left transition-colors spring-effects-fast',
          isLinksRoute
            ? 'bg-secondary-container font-medium text-on-secondary-container'
            : 'text-on-surface-variant hover:bg-on-surface/8 hover:text-on-surface',
        ]"
        @click="openLinks"
      >
        <MIcon name="auto_awesome" :size="20" :class="isLinksRoute ? 'text-primary' : ''" />
        <span class="min-w-0 flex-1 truncate typescale-label-lg">猫咖严选</span>
        <MIcon name="chevron_right" :size="18" class="opacity-60" />
      </button>

      <MSegmentedButton
        :model-value="currentCategory"
        :items="categoryOptions"
        density="compact"
        aria-label="资料分类切换"
        class="w-full"
        @update:model-value="switchCategory"
      />
    </div>

    <div class="flex min-h-0 flex-1 flex-col pt-3">
      <CatalogPanel
        v-if="currentCategory === 'course'"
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

      <nav
        v-else
        aria-label="专业专题目录"
        class="flex min-h-0 flex-1 flex-col gap-2"
      >
        <div class="flex items-center justify-between px-3">
          <span class="typescale-label-lg text-on-surface-variant">专业专题目录</span>
          <MButton
            v-if="selectedCollectionId"
            variant="text"
            size="xs"
            @click="selectAllMajorMaterials"
          >
            查看全部
          </MButton>
        </div>

        <div class="px-3">
          <div
            class="flex h-9 cursor-text items-center gap-2 rounded-full border border-outline-variant/70 bg-surface px-3 transition-colors spring-effects-fast focus-within:border-primary"
            @click="($event.currentTarget as HTMLElement).querySelector('input')?.focus()"
          >
            <MIcon name="search" :size="18" class="select-none text-on-surface-variant" />
            <input
              v-model="topicFilterText"
              type="search"
              placeholder="筛选专业专题..."
              aria-label="筛选专业专题"
              class="min-w-0 flex-1 bg-transparent typescale-body-sm text-on-surface outline-none placeholder:select-none placeholder:text-on-surface-variant/70"
            />
            <button
              v-if="topicFilterText"
              type="button"
              aria-label="清空专题筛选"
              class="inline-flex h-5 w-5 cursor-pointer items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-on-surface/10"
              @click="topicFilterText = ''"
            >
              <MIcon name="close" :size="14" />
            </button>
          </div>
        </div>

        <div class="scrollbar-inset-rounded min-h-0 flex-1 overflow-y-auto overscroll-contain px-2">
          <div v-if="catalog.publicCollectionsLoading && catalog.publicCollections.length === 0" class="space-y-2 px-2 py-2">
            <MSkeleton v-for="n in 4" :key="n" variant="text" :lines="1" />
          </div>

          <template v-else>
            <p
              v-if="filteredPublicCollections.length === 0"
              class="px-3 py-6 text-center typescale-body-sm text-on-surface-variant"
            >
              {{ topicFilterText.trim() ? '没有匹配的专业专题' : '暂无专业专题' }}
            </p>

            <ul v-else role="list" class="space-y-0.5">
              <li v-for="col in filteredPublicCollections" :key="col.id" class="list-none">
                <button
                  type="button"
                  :aria-current="selectedCollectionId === col.id ? 'true' : undefined"
                  :class="[
                    'flex min-h-9 w-full cursor-pointer items-center gap-2 rounded-full px-3 py-1.5 text-left transition-colors spring-effects-fast',
                    selectedCollectionId === col.id
                      ? 'bg-secondary-container font-medium text-on-secondary-container'
                      : 'text-on-surface-variant hover:bg-on-surface/8 hover:text-on-surface',
                  ]"
                  @click="selectPublicCollection(col.id)"
                >
                  <span
                    :class="[
                      'h-1.5 w-1.5 shrink-0 rounded-full transition-colors spring-effects-fast',
                      selectedCollectionId === col.id ? 'bg-primary' : 'bg-outline-variant',
                    ]"
                  />
                  <span class="min-w-0 flex-1 truncate leading-snug typescale-body-md">
                    {{ col.title }}
                  </span>
                  <span class="shrink-0 typescale-label-sm tabular-nums text-on-surface-variant">
                    {{ col.item_count }}
                  </span>
                </button>
              </li>
            </ul>
          </template>
        </div>
      </nav>
    </div>
  </div>
</template>
