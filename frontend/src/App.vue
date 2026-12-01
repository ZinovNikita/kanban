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
    <UMain>
      <NuxtLayout>
        <router-view />
      </NuxtLayout>
    </UMain>
  </UApp>
</template>

<style scoped></style>
