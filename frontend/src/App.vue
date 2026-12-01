<script setup lang="ts">
import { onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import AppHeader from './components/app/AppHeader.vue';

const auth = useAuthStore()

onMounted(() => {
  auth.fetchMe()
})
</script>

<template>
  <UApp>
    <AppHeader />
    <UMain :ui="{ base: 'main-h p-5' }">
      <router-view />
    </UMain>
  </UApp>
</template>

<style scoped>
.main-h {
  min-height: calc(100vh - 84px);
  max-height: calc(100vh - 84px);
  height: calc(100vh - 84px);
}
</style>
