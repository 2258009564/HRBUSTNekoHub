<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import CampusLinkCard from '../components/CampusLinkCard.vue'
import {
  CAMPUS_LINKS,
  CAMPUS_LINK_CATEGORIES,
  type CampusLinkCategory,
} from '../data/campusLinks'
import { MButton, MChip, MEmptyState } from '../m3'

const route = useRoute()
const router = useRouter()

const keyword = computed(() =>
  typeof route.query.q === 'string' ? route.query.q.trim().toLowerCase() : '',
)

const selectedCategory = computed<CampusLinkCategory>(() => {
  const cat = route.query.cat
  if (cat === 'tool' || cat === 'tutorial' || cat === 'resource') {
    return cat
  }
  return 'all'
})

const filteredItems = computed(() => {
  const q = keyword.value
  const cat = selectedCategory.value
  return CAMPUS_LINKS.filter((item) => {
    if (cat !== 'all' && item.category !== cat) return false
    if (!q) return true
    const haystack = [
      item.title,
      item.description,
      item.url,
      item.source ?? '',
      item.badge ?? '',
      ...item.tags,
    ]
      .join(' ')
      .toLowerCase()
    return haystack.includes(q)
  })
})

function setCategory(cat: CampusLinkCategory) {
  const next: Record<string, string> = {}
  for (const [k, v] of Object.entries(route.query)) {
    if (k === 'cat' || typeof v !== 'string' || !v) continue
    next[k] = v
  }
  if (cat !== 'all') next.cat = cat
  router.replace({ query: next })
}

function resetFilters() {
  router.replace({ path: '/links' })
}
</script>

<template>
  <div class="w-full px-4 py-5 sm:px-6">
    <!-- 分类筛选条 -->
    <div class="mb-4 flex flex-wrap items-center gap-2">
      <MChip
        v-for="cat in CAMPUS_LINK_CATEGORIES"
        :key="cat.value"
        :label="cat.label"
        :selected="selectedCategory === cat.value"
        variant="filter"
        @click="setCategory(cat.value)"
      />
    </div>

    <!-- 空状态 -->
    <MEmptyState
      v-if="filteredItems.length === 0"
      icon="auto_awesome"
      title="暂无匹配的严选收录"
      description="换个关键词或分类试试看吧"
      class="py-12"
    >
      <template #action>
        <MButton variant="tonal" @click="resetFilters">重置筛选</MButton>
      </template>
    </MEmptyState>

    <!-- 响应式瀑布流卡片 -->
    <div
      v-else
      class="columns-1 gap-4 sm:columns-2 lg:columns-3 xl:columns-4 2xl:columns-5"
    >
      <div
        v-for="item in filteredItems"
        :key="item.id"
        class="mb-4 break-inside-avoid"
      >
        <CampusLinkCard :item="item" />
      </div>
    </div>
  </div>
</template>
