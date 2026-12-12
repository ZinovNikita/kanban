<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import type { NavigationMenuItem } from '@nuxt/ui'
import { useAuthStore } from '@/stores/auth'
import { useRouter } from 'vue-router'

const auth = useAuthStore()
const router = useRouter()

async function handleLogout() {
  await auth.logout()
  router.push('/login')
}

const route = useRoute()

const items = computed<NavigationMenuItem[]>(() => [
  {
    label: 'Доски',
    to: '/',
    active: route.path === '/'
  }
])
</script>

<template>
  <UHeader title="">
    <UNavigationMenu :items="items" />
    <template #title>
      <UButton color="neutral" variant="ghost" class="font-bold text-xl" to="/" icon="i-lucide-piggy-bank" >Кабан</UButton>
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
