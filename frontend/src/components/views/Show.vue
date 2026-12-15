<script setup lang="ts">
import { ref, onMounted, computed, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { ButtonProps } from '@nuxt/ui'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api/client'
import { onWs } from '@/api/ws'
import Group from '@/components/groups/Group.vue'
import Members from '@/components/views/Members.vue'

const toast = useToast()
const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
  
const offMove = onWs('task_moved', (payload: MovePayload) => {
  console.log(payload)
  if (payload.from_view_id !== viewId.value && payload.to_view_id !== viewId.value)
    return

  load()

  if (payload.to_view_id === viewId.value) {
    toast.add({
      title: 'Внесены изменения',
      description: payload.message
    })
  }
})

const groups = ref<Group[]>([])
const groupsRefs = ref<Record<string, any>>({})
const loading = ref(false)
const inbox = ref<Group>()
const inboxShow = ref(false)

const addOpen = ref(false)
const usersOpen = ref(false)
const isOwner = ref(false)
const newName = ref('')
const saving = ref(false)
const deleteOpen = ref(false)
const view = ref<View | null>((history.state?.view as View) ?? null)

const viewId = computed(() => route.params.id as string)
const pageButtons = computed<ButtonProps[]>(() => {
  const buttons: ButtonProps[] = []
  if(auth.inbox_view_id != viewId.value) {
    buttons.push({
      label: 'Участники',
      icon: 'i-lucide-users',
      onClick: () => { usersOpen.value = true },
    })
    if (isOwner.value) {
      buttons.unshift({
        label: 'Добавить колонку',
        icon: 'i-lucide-plus',
        onClick: () => { addOpen.value = true },
      })
      buttons.push({
        label: 'Удалить эту доску',
        icon: 'i-lucide-app-window-x',
        onClick: () => { deleteOpen.value = true },
      })
    }
    if (inbox.value) {
      buttons.unshift({
        label: `${inboxShow.value ? 'Скрыть' : 'Показать'} мусорку`,
        icon: 'i-lucide-inbox',
        onClick: () => { inboxShow.value = !inboxShow.value },
      })
    }
  }
  return buttons
})

onMounted(async () => {
	if (!view.value) {
		loading.value = true
		try {
			view.value = await api<View>(`/views/${viewId.value}`)
      isOwner.value = view.value.created_by_id === auth.user?.id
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
  offMove()
})

function measure() {
  const el = document.querySelector<HTMLElement>('#scroll-area')
  if (!el || !el.style) return
  el.style.height = `calc(100vh - ${el.offsetTop}px)`
}

async function load() {
  loading.value = true
  try {
    groups.value = []
    const resp = await api<{ items: Group[]; meta: unknown }>(
      `/groups?view_id=${viewId.value}&sort=position&order=ASC`,
    )
    groups.value = resp.items
    inbox.value = {} as Group
    inbox.value = await api<Group>(`/groups/${auth.inbox_group_id}`)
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
async function deleteView() {
  saving.value = true
  try {
    await api(`/views/${viewId.value}`, { method: 'DELETE' })
    deleteOpen.value = false
    router.push({ path: '/' })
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
      <Group v-if="inboxShow && inbox" :group="inbox" :can-edit="false" :key="inbox.id" />
      <Group v-for="col in groups" :group="col" :can-edit="isOwner" :key="col.id"/>
    </UScrollArea>
  </Page>

  <Members v-model:open="usersOpen" :can-edit="isOwner" :view-id="viewId" />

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

  <UModal v-model:open="deleteOpen" title="Вы уверены что хотите удалить доску?">
    <template #body>
      При удалении доски, все задачи будут перенесены в "Мусорку"?
    </template>
    <template #footer>
      <UButton variant="ghost" @click="deleteOpen = false">Отмена</UButton>
      <UButton :loading="saving" @click="deleteView">
        Удалить
      </UButton>
    </template>
  </UModal>

</template>
