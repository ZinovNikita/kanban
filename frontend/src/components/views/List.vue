<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import type { ButtonProps, CardProps, DropdownMenuItem } from '@nuxt/ui'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api/client'
import Page from '@/components/app/Page.vue'

const toast = useToast()
const router = useRouter()
const auth = useAuthStore()

const loading = ref(false)
const items = ref<CardProps[]>([])
const itemsMember = ref<CardProps[]>([])
const inbox = ref<CardProps[]>([])
const templates = ref<DropdownMenuItem[]>([])

const isCreateOpen = ref(false)
const newName = ref('')
const createError = ref('')
const creating = ref(false)

function toCards(views: View[], icon: string): CardProps[] {
  return views.map(view => ({
    title: view.name,
    description: formatDate(view.created_at),
    icon,
    //variant: '',
    to: `/views/${view.id}`,
    onClick: (e: MouseEvent) => {
      e.preventDefault()
      openView(view)
    }
  }))
}

const pageButtons = ref<ButtonProps[]>([
  {
    label: 'Создать',
    icon: 'i-lucide-app-window-plus',
    onClick: () => {
      isCreateOpen.value = true
    }
  }
])

onMounted(load)

function openView(view: View) {
  router.push({
    path: `/views/${view.id}`,
    state: { view: JSON.parse(JSON.stringify(view)) },
  })
}

const formatDate = (isoString: string): string => {
  try {
    const date = new Date(isoString)
    if (isNaN(date.getTime())) return '-'
    return date.toLocaleDateString()
  } catch (e) {
    return '-'
  }
}

async function load() {
  if (!auth.user) {
    router.push({ path: `/login` })
    return
  }
  document.title = 'Кабан | Доски пользователя'

  loading.value = true
  try {
    const rv = await api<{ items: View[] }>('/views')
    items.value = toCards(rv.items, 'i-lucide-user-round-star')
    const ra = await api<{ items: Access[] }>(`/access?user_id=${auth.user?.id}`)
    itemsMember.value = toCards(ra.items.map(({view}) => view), 'i-lucide-user-round-plus')
    const ri = await api<View>(`/views/${auth.inbox_view_id}`)
    inbox.value = toCards([ri], 'i-lucide-inbox')
    const tmp = await api<{items: Template[]}>(`/templates`)
    templates.value = tmp.items.map((t: Template) => {
      return {
        label: t.name,
        icon: 'i-lucide-app-window-plus',
        onSelect: () => {
          createByTemplate(t)
        }
      } as DropdownMenuItem
    })
  } catch (e) {
    toast.add({
      title: 'Ошибка',
      description: (e as Error).message
    })
  } finally {
    loading.value = false
  }
}

async function create() {
  createError.value = ''
  if (!newName.value.trim()) {
    createError.value = 'Введите название'
    return
  }
  creating.value = true
  try {
    await api<View>('/views?created_by_id='+auth.user?.id, {
      method: 'POST',
      body: JSON.stringify({ name: newName.value.trim() }),
    })
    newName.value = ''
    isCreateOpen.value = false
    await load()
  } catch (e) {
    createError.value = (e as Error).message
  } finally {
    creating.value = false
  }
}

async function createByTemplate(t: Template) {
  creating.value = true
  try {
    const view = await api<View>(`/templates/${t.id}/view`, {
      method: 'POST',
      body: JSON.stringify({
        name: t.name,
        groups: t.groups
      }),
    })
    openView(view)
  } catch (e) {
    toast.add({
      title: 'Ошибка',
      description: (e as Error).message
    })
  } finally {
    creating.value = false
  }
}
</script>

<template>
  <Page title="Доски" :links="pageButtons">
    <template #custom-links>
      <UDropdownMenu v-if="templates && templates.length > 0"
        :items="templates"
        :content="{
          align: 'start',
          side: 'bottom',
          sideOffset: 8
        }"
      >
        <UButton label="Создать по шаблону" icon="i-lucide-menu" color="neutral" variant="outline" />
      </UDropdownMenu>
    </template>
    <h2 class="text-xl mb-2 font-bold">Я Владелец</h2>
    <UPageGrid>
      <UPageCard v-for="(card, index) in items" :key="'owner-'+index" v-bind="card" />
    </UPageGrid>
    <h2 class="text-xl mb-2 font-bold">Я Участник</h2>
    <UPageGrid>
      <UPageCard v-for="(card, index) in itemsMember" :key="'member-'+index" v-bind="card" />
    </UPageGrid>
    <h2 class="text-xl mb-2 font-bold">Мусорка</h2>
    <UPageGrid>
      <UPageCard v-for="(card, index) in inbox" :key="'inbox-'+index" v-bind="card" />
    </UPageGrid>
  </Page>
  <UModal v-model:open="isCreateOpen" title="Создать доску">
    <template #body>
      <UFormField label="Название" :error="createError">
        <UInput v-model="newName" placeholder="Мои задачи" class="w-full" @keydown.enter="create" />
      </UFormField>
    </template>
    <template #footer>
      <UButton variant="ghost" @click="isCreateOpen = false">Отмена</UButton>
      <UButton :loading="creating" @click="create">Создать</UButton>
    </template>
  </UModal>
</template>
