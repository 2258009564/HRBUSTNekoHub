<script setup lang="ts">
import { RouterView } from 'vue-router'
import { MSnackbarHost } from './m3'
</script>

<template>
  <RouterView />
  <MSnackbarHost />
</template>
