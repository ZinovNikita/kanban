<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '@/api/client'
import Group from '../groups/Group.vue'

interface ViewItem {
  id: string
  name: string
  owner_id: string | null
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
const newName = ref('')
const saving = ref(false)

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
})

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
  <div class="flex flex-col h-screen p-4 gap-4 min-h-0">
    <div class="flex items-center justify-between">
      <h1 class="text-xl font-semibold">{{view?.name}}</h1>
    </div>

    <p v-if="serverError" class="text-sm text-red-500">{{ serverError }}</p>

    <UScrollArea orientation="horizontal" class="flex-1 min-h-0">
      <div class="flex gap-4 p-1 w-max h-full">
        <Group
          v-for="col in groups"
          :key="col.id"
          class="w-72 shrink-0 rounded-lg border bg-default p-3"
          :group="col"
        />
        <UCard class="w-72 shrink-0">
          <UButton block variant="outline" @click="addOpen = true">
            + Добавить колонку
          </UButton>
        </UCard>
      </div>
    </UScrollArea>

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
  </div>
</template>
