<script setup lang="ts">
import { computed, ref, useSlots } from 'vue'

/**
 * M3E button group：相连的按钮组，按下时把相邻按钮向外推开。
 * 用法：<MButtonGroup><MButton>…</MButton><MButton>…</MButton></MButtonGroup>
 */
const slots = useSlots()
const pressed = ref(-1)

const nodes = computed(() => slots.default?.() ?? [])

function itemClass(index: number) {
  const total = nodes.value.length
  const isFirst = index === 0
  const isLast = index === total - 1
  const corners =
    total === 1
      ? 'rounded-full'
      : isFirst
        ? 'rounded-l-full'
        : isLast
          ? 'rounded-r-full'
          : 'rounded-none'

  const push =
    pressed.value === -1
      ? ''
      : pressed.value === index
        ? 'scale-[1.03] z-10'
        : index < pressed.value
          ? '-translate-x-1'
          : 'translate-x-1'

  return `${corners} ${push} transition-[transform,border-radius] spring-spatial-fast [&>*]:rounded-none`
}

function onPointerDown(event: PointerEvent) {
  const container = event.currentTarget as HTMLElement
  const target = (event.target as HTMLElement).closest('button, a, [role="button"]')
  if (!target) return
  pressed.value = Array.from(container.children).findIndex((child) => child.contains(target))
}

function release() {
  pressed.value = -1
}
</script>

<template>
  <div
    class="inline-flex items-stretch"
    role="group"
    @pointerdown="onPointerDown"
    @pointerup="release"
    @pointerleave="release"
    @pointercancel="release"
  >
    <div v-for="(node, index) in nodes" :key="index" :class="itemClass(index)">
      <component :is="node" />
    </div>
  </div>
</template>
