<script setup lang="ts">
import { ref, onMounted, h, resolveComponent } from 'vue'
import type { TableColumn, ButtonProps } from '@nuxt/ui'
import { useAuthStore } from '@/stores/auth'
import { useRouter } from 'vue-router'
import { api } from '@/api/client'
import Page from '../app/Page.vue'

const router = useRouter()
const auth = useAuthStore()

interface ViewItem {
  id: string
  name: string
  created_by_id: string | null
  created_at: string
}

const items = ref<ViewItem[]>([])
const loading = ref(false)
const serverError = ref('')

const isCreateOpen = ref(false)
const newName = ref('')
const createError = ref('')
const creating = ref(false)

const columns: TableColumn<ViewItem>[] = [
  {
    accessorKey: 'name',
    header: 'Название',
    cell: ({ row }) => {
      const view = row.original
      return h('a', {
        href: `/views/${view.id}`,
        class: 'font-medium text-highlighted hover:underline',
        onClick: (e: MouseEvent) => {
          e.preventDefault()
          openView(view)
        },
      }, () => view.name)
    }
  },
  {
    accessorKey: 'created_at',
    header: 'Дата создания',
    cell: ({ row }) => {
      return h('span', {}, formatDate(row.original.created_at))
    }
  }
]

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

function openView(view: ViewItem) {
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
  loading.value = true
  serverError.value = ''
  try {
    const resp = await api<{ items: ViewItem[] }>('/views')
    items.value = resp.items
  } catch (e) {
    serverError.value = (e as Error).message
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
    await api<ViewItem>('/views?created_by_id='+auth.user?.id, {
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
</script>

<template>
  <Page title="Доски" :links="pageButtons" :description="serverError || undefined">
    <UTable :columns="columns" :data="items" :loading="loading">
      <template #empty>Нет досок</template>
    </UTable>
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
