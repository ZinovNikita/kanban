<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import type { NavigationMenuItem } from '@nuxt/ui'
import { useAuthStore } from '@/stores/auth'
import Search from '@/components/app/Search.vue'

const auth = useAuthStore()
const router = useRouter()

async function handleLogout() {
  await auth.logout()
  router.push('/login')
}


const searchTask = ref<SearchItem|null>()

watch(searchTask, (t: any) => {
  if (!t || !t.task || !t.task.group || !t.task.group.view_id)
    return
  router.push({
    path: `/views/${t.task.group.view_id}`,
    query: {
      task_id: t.task.id
    },
    state: {
      task: JSON.parse(JSON.stringify(t.task))
    }
  })
  searchTask.value = null
}, { deep: true, immediate: true })

function mapItems(t: Task): SearchItem {
  return {
    value: t.id,
    label: t.title,
    description: `Доска: ${t.group.view.name}, Колонка: ${t.group.name}, Исполнитель: ${t.executor?.name || '-'}`,
    task: t,
  }
}

</script>

<template>
  <UHeader>
    <template #title>
      <UButton color="neutral" variant="ghost" class="font-bold text-xl" to="/" icon="i-lucide-piggy-bank" >Кабан</UButton>
    </template>
    <Search v-model:value="searchTask" path="/tasks/search" class="min-w-[50vw]"
      :map-items="mapItems"/>
    <template #body>
      <Search v-model:value="searchTask" path="/tasks/search"
        :map-items="mapItems"/>
    </template>
    <template #right>
      <UColorModeButton />
      <template v-if="auth.user">
        <span class="text-sm text-muted">{{ auth.user.name }}</span>
        <UButton color="neutral" variant="ghost" @click="handleLogout">Выйти</UButton>
      </template>
      <template v-else>
        <UButton color="neutral" variant="ghost" to="/register">Регистрация</UButton>
        <UButton color="neutral" variant="ghost" to="/login">Войти</UButton>
      </template>
    </template>
  </UHeader>
</template>
