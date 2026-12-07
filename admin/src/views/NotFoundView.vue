<script setup lang="ts">
import { useRouter } from 'vue-router'
import { MButton, MEmptyState } from '../m3'

const router = useRouter()
</script>

<template>
  <div class="mx-auto w-full max-w-3xl px-4 py-16">
    <MEmptyState icon="explore_off" title="页面不存在" description="你访问的地址可能已变更或从未存在过">
      <template #actions>
        <MButton variant="filled" icon="flag" @click="router.push({ name: 'reports' })">
          回到举报审核
        </MButton>
      </template>
    </MEmptyState>
  </div>
</template>
