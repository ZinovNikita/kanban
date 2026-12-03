<script setup lang="ts">
import { ref, onMounted, computed, onBeforeUnmount, useTemplateRef } from 'vue'
import { useRoute } from 'vue-router'
import type { ButtonProps } from '@nuxt/ui'
import { api } from '@/api/client'
import Group from '../groups/Group.vue'

interface ViewItem {
  id: string
  name: string
  created_by_id: string | null
  created_at: string
}

interface GroupItem {
  id: string
  view_id: string
  name: string
  position: number
}

const route = useRoute()
const viewId = computed(() => route.params.id as string)

const view = ref<ViewItem | null>((history.state?.view as ViewItem) ?? null)

const groups = ref<GroupItem[]>([])
const loading = ref(false)
const serverError = ref('')

const addOpen = ref(false)
const usersOpen = ref(false)
const newName = ref('')
const saving = ref(false)

const pageButtons = ref<ButtonProps[]>([
  {
    label: 'Добавить колонку',
    icon: 'i-lucide-plus',
    onClick: () => {
      addOpen.value = true
    }
  },
  {
    label: 'Пользователи',
    icon: 'i-lucide-users',
    onClick: () => {
      usersOpen.value = true
    }
  }
])

onMounted(async () => {
	if (!view.value) {
		loading.value = true
		try {
			view.value = await api<ViewItem>(`/views/${viewId.value}`)
		} catch (e) {
			serverError.value = (e as Error).message
			return
		} finally {
			loading.value = false
		}
	}
	await load()
  window.addEventListener('resize', measure)
  measure()
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', measure)
})

function measure() {
  const el = document.querySelector<HTMLElement>('#scroll-area')
  if (!el || !el.style) return
  el.style.height = `calc(100vh - ${el.offsetTop}px)`
}

async function load() {
  loading.value = true
  serverError.value = ''
  try {
    const resp = await api<{ items: GroupItem[]; meta: unknown }>(
      `/groups?view_id=${viewId.value}&sort=position&order=ASC`,
    )
    groups.value = resp.items
  } catch (e) {
    serverError.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

async function addGroup() {
  if (!newName.value.trim()) return
  saving.value = true
  try {
    await api('/groups', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ view_id: viewId.value, name: newName.value.trim() }),
    })
    addOpen.value = false
    newName.value = ''
    await load()
  } catch (e) {
    serverError.value = (e as Error).message
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <Page :title="view?.name" :links="pageButtons" :description="serverError || undefined">
    <UScrollArea id="scroll-area" orientation="horizontal" class="w-full h-full" :ui="{viewport: 'h-full'}">
      <Group v-for="col in groups" :group="col" :key="col.id"/>
    </UScrollArea>
  </Page>

  <UModal v-model:open="addOpen" title="Новая колонка">
    <template #body>
      <UInput
        v-model="newName"
        placeholder="Название колонки"
        class="w-full"
        @keydown.enter="addGroup"
      />
    </template>
    <template #footer>
      <UButton variant="ghost" @click="addOpen = false">Отмена</UButton>
      <UButton :loading="saving" :disabled="!newName.trim()" @click="addGroup">
        Создать
      </UButton>
    </template>
  </UModal>
</template>
