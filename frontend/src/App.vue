<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { wsBus } from '@/api/wsBus.ts'
import AppHeader from '@/components/app/Header.vue';

const toast = useToast()
const auth = useAuthStore()

onMounted(() => {
  auth.fetchMe()
})

const offComment = wsBus.on('comment_created', (c: Comment) => {
  toast.add({
    title: 'Новый комментарий',
    description: `${c.created_by.name} оставил комментарий к «${c.task.title}»`,
    icon: 'i-lucide-message-circle',
    color: 'info'
  })
})

onUnmounted(() => { offComment() })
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
