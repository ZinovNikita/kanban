<script setup lang="ts">
import { ref, onMounted, computed, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import type { ButtonProps } from '@nuxt/ui'
import { api } from '@/api/client'
import Group from '../groups/Group.vue'
import Members from './Members.vue'

const toast = useToast()
const route = useRoute()
const viewId = computed(() => route.params.id as string)

const view = ref<View | null>((history.state?.view as View) ?? null)

const groups = ref<Group[]>([])
const loading = ref(false)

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
			view.value = await api<View>(`/views/${viewId.value}`)
		} catch (e) {
      toast.add({
        title: 'Ошибка',
        description: (e as Error).message
      })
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
  try {
    const resp = await api<{ items: Group[]; meta: unknown }>(
      `/groups?view_id=${viewId.value}&sort=position&order=ASC`,
    )
    groups.value = resp.items
  } catch (e) {
    toast.add({
      title: 'Ошибка',
      description: (e as Error).message
    })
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
    toast.add({
      title: 'Ошибка',
      description: (e as Error).message
    })
  } finally {
    saving.value = false
  }
}
</script>
<template>
  <Page :title="view?.name" :links="pageButtons">
    <UScrollArea id="scroll-area" orientation="horizontal" class="w-full h-full" :ui="{viewport: 'h-full'}">
      <Group v-for="col in groups" :group="col" :key="col.id"/>
    </UScrollArea>
  </Page>

  <UModal v-model:open="addOpen" title="Новая колонка">
    <template #body>
      <UInput v-model="newName" placeholder="Название колонки" class="w-full" @keydown.enter="addGroup"/>
    </template>
    <template #footer>
      <UButton variant="ghost" @click="addOpen = false">Отмена</UButton>
      <UButton :loading="saving" :disabled="!newName.trim()" @click="addGroup">
        Создать
      </UButton>
    </template>
  </UModal>

  <Members v-model:open="usersOpen" :view-id="viewId" />

</template>
