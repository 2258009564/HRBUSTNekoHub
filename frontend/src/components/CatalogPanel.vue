<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { MButton, MIcon, MSkeleton } from '../m3'
import type { Major } from '../types'

const props = withDefaults(
  defineProps<{
    majors: Major[]
    selectedCollege: string
    selectedMajorId: number | null
    userMajorId?: number | null
    expanded: Record<string, boolean>
    loading?: boolean
  }>(),
  { loading: false, userMajorId: null },
)

const emit = defineEmits<{
  selectAll: []
  selectMajor: [major: Major]
  toggleCollege: [college: string]
}>()

const filterText = ref('')
const scrollContainer = ref<HTMLElement | null>(null)

const scrollTargetMajorId = computed(() => props.selectedMajorId ?? props.userMajorId ?? null)

const groups = computed(() => {
  const query = filterText.value.trim().toLowerCase()
  const map = new Map<string, Major[]>()
  for (const major of props.majors) {
    if (query) {
      const hitCollege = major.college.toLowerCase().includes(query)
      const hitMajor = major.name.toLowerCase().includes(query)
      if (!hitCollege && !hitMajor) continue
    }
    const list = map.get(major.college) ?? []
    list.push(major)
    map.set(major.college, list)
  }
  return Array.from(map.entries()).map(([college, majors]) => ({ college, majors }))
})

const isFiltering = computed(() => filterText.value.trim().length > 0)

function isExpanded(college: string) {
  return isFiltering.value || !!props.expanded[college]
}

async function scrollTargetIntoView(behavior: ScrollBehavior = 'smooth') {
  if (!scrollTargetMajorId.value || !scrollContainer.value) return
  await nextTick()
  const target = scrollContainer.value.querySelector<HTMLElement>('[data-scroll-target="true"]')
  if (!target) return
  target.scrollIntoView({ behavior, block: 'nearest' })
}

watch(
  () => [scrollTargetMajorId.value, props.majors.length],
  ([majorId, count]) => {
    if (!majorId || !count) return
    window.setTimeout(() => {
      scrollTargetIntoView('smooth')
    }, 460)
  },
)

onMounted(() => {
  if (!scrollTargetMajorId.value) return
  if (typeof CSS === 'undefined' || !CSS.supports('scroll-initial-target', 'nearest')) {
    window.setTimeout(() => {
      scrollTargetIntoView('instant')
    }, 460)
  }
})
</script>

<template>
  <nav aria-label="学院与专业目录" class="flex min-h-0 flex-1 flex-col gap-2">
    <div class="flex items-center justify-between px-3">
      <span class="typescale-label-lg text-on-surface-variant">学院与专业目录</span>
      <MButton
        v-if="selectedMajorId || selectedCollege"
        variant="text"
        size="xs"
        @click="emit('selectAll')"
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
          v-model="filterText"
          type="search"
          placeholder="筛选学院或专业..."
          aria-label="筛选学院或专业"
          class="min-w-0 flex-1 bg-transparent typescale-body-sm text-on-surface outline-none placeholder:select-none placeholder:text-on-surface-variant/70"
        />
        <button
          v-if="filterText"
          type="button"
          aria-label="清空目录筛选"
          class="inline-flex h-5 w-5 cursor-pointer items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-on-surface/10"
          @click="filterText = ''"
        >
          <MIcon name="close" :size="14" />
        </button>
      </div>
    </div>

    <div
      ref="scrollContainer"
      class="scrollbar-inset-rounded min-h-0 flex-1 overflow-y-auto overscroll-contain px-2"
    >
      <div v-if="loading && majors.length === 0" class="space-y-2 px-2 py-2">
        <MSkeleton v-for="n in 6" :key="n" variant="text" :lines="1" />
      </div>

      <template v-else>
        <button
          type="button"
          :aria-current="!selectedMajorId && !selectedCollege ? 'true' : undefined"
          :class="[
            'flex min-h-10 w-full cursor-pointer items-center gap-3 rounded-full px-3 py-2 text-left transition-colors spring-effects-fast',
            !selectedMajorId && !selectedCollege
              ? 'bg-secondary-container font-medium text-on-secondary-container'
              : 'text-on-surface hover:bg-on-surface/8',
          ]"
          @click="emit('selectAll')"
        >
          <MIcon
            name="folder_open"
            :size="20"
            :filled="!selectedMajorId && !selectedCollege"
          />
          <span class="min-w-0 flex-1 truncate typescale-body-md">全校全部专业</span>
        </button>

        <p
          v-if="groups.length === 0"
          class="px-3 py-6 text-center typescale-body-sm text-on-surface-variant"
        >
          {{ isFiltering ? '没有匹配的学院或专业' : '暂无专业目录' }}
        </p>

        <ul v-else role="list" class="mt-1 space-y-0.5">
          <li v-for="group in groups" :key="group.college" class="list-none">
            <button
              type="button"
              :aria-expanded="isExpanded(group.college)"
              class="flex min-h-10 w-full cursor-pointer items-center gap-2 rounded-full px-3 py-2 text-left text-on-surface transition-colors spring-effects-fast hover:bg-on-surface/8"
              @click="emit('toggleCollege', group.college)"
            >
              <MIcon
                name="expand_more"
                :size="18"
                :class="[
                  'text-on-surface-variant transition-transform spring-spatial-fast',
                  isExpanded(group.college) ? 'rotate-180' : '',
                ]"
              />
              <span class="min-w-0 flex-1 typescale-body-md font-medium leading-snug">
                {{ group.college }}
              </span>
              <span class="shrink-0 typescale-label-sm tabular-nums text-on-surface-variant">
                {{ group.majors.length }}
              </span>
            </button>

            <div
              class="catalog-accordion"
              :data-open="isExpanded(group.college) ? 'true' : 'false'"
              :aria-hidden="!isExpanded(group.college) || undefined"
              :inert="!isExpanded(group.college) || undefined"
            >
              <div class="catalog-accordion-inner">
                <ul role="list" class="space-y-0.5 py-1 pr-1 pl-5">
                  <li v-for="major in group.majors" :key="major.id" class="list-none">
                    <button
                      type="button"
                      :data-scroll-target="scrollTargetMajorId === major.id ? 'true' : undefined"
                      :aria-current="selectedMajorId === major.id ? 'true' : undefined"
                      :class="[
                        'flex min-h-9 w-full cursor-pointer items-center gap-2 rounded-full px-3 py-1.5 text-left transition-colors spring-effects-fast',
                        scrollTargetMajorId === major.id ? 'catalog-scroll-target' : '',
                        selectedMajorId === major.id
                          ? 'bg-secondary-container font-medium text-on-secondary-container'
                          : 'text-on-surface-variant hover:bg-on-surface/8 hover:text-on-surface',
                      ]"
                      @click="emit('selectMajor', major)"
                    >
                      <span
                        :class="[
                          'h-1.5 w-1.5 shrink-0 rounded-full transition-colors spring-effects-fast',
                          selectedMajorId === major.id ? 'bg-primary' : 'bg-outline-variant',
                        ]"
                      />
                      <span class="min-w-0 flex-1 leading-snug typescale-body-md">
                        {{ major.name }}
                      </span>
                      <span
                        v-if="userMajorId === major.id"
                        class="shrink-0 rounded-full bg-primary/12 px-2 py-0.5 typescale-label-sm text-primary"
                      >
                        我的
                      </span>
                    </button>
                  </li>
                </ul>
              </div>
            </div>
          </li>
        </ul>
      </template>
    </div>
  </nav>
</template>

<style scoped>
.catalog-accordion {
  display: grid;
  grid-template-rows: 0fr;
  opacity: 0;
  visibility: hidden;
  transition:
    grid-template-rows var(--md-sys-motion-spring-spatial-default-duration)
      var(--md-sys-motion-spring-spatial-default),
    opacity var(--md-sys-motion-spring-effects-default-duration)
      var(--md-sys-motion-spring-effects-default),
    visibility 0s linear var(--md-sys-motion-spring-spatial-default-duration);
}

.catalog-accordion[data-open='true'] {
  grid-template-rows: 1fr;
  opacity: 1;
  visibility: visible;
  transition:
    grid-template-rows var(--md-sys-motion-spring-spatial-default-duration)
      var(--md-sys-motion-spring-spatial-default),
    opacity var(--md-sys-motion-spring-effects-default-duration)
      var(--md-sys-motion-spring-effects-default),
    visibility 0s linear 0s;
}

.catalog-accordion-inner {
  min-height: 0;
  overflow: hidden;
}

.catalog-scroll-target {
  scroll-initial-target: nearest;
}

@media (prefers-reduced-motion: reduce) {
  .catalog-accordion,
  .catalog-accordion[data-open='true'] {
    transition: none;
  }
}
</style>
