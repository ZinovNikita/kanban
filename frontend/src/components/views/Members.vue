<script setup lang="ts">
import { ref, watch } from 'vue'
import type { TableColumn } from '@nuxt/ui'
import { api } from '@/api/client'

const toast = useToast()
const props = defineProps<{
  viewId: string,
  canEdit: boolean
}>()

const open = defineModel<boolean>('open', { required: true })

const members = ref<Access[]>([])
const membersLoading = ref(false)
const picked = ref<SearchItem | undefined>()

watch(open, async (isOpen) => {
  if (isOpen) await loadMembers()
})

async function loadMembers() {
  membersLoading.value = true
  try {
    const resp = await api<{ items: Access[] }>(`/access?view_id=${props.viewId}`)
    members.value = resp.items
  } catch (e) {
    toast.add({ title: 'Ошибка', description: (e as Error).message })
  } finally {
    membersLoading.value = false
  }
}

async function addUser(userId: SearchItem['value']) {
  try {
    await api('/access', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        user_id: userId,
        view_id: props.viewId
      }),
    })
    await loadMembers()
  } catch (e) {
    toast.add({ title: 'Ошибка', description: (e as Error).message })
  }
}

async function removeUser(aid: string) {
  try {
    await api(`/access/${aid}`, { method: 'DELETE' })
    await loadMembers()
  } catch (e) {
    toast.add({ title: 'Ошибка', description: (e as Error).message })
  }
}

function onPick() {
  if (picked.value)
    addUser(picked.value.value)
}

const memberColumns: TableColumn<Access>[] = [
  { accessorKey: 'name', header: 'Имя', cell: ({ row }) => row.original.user.name },
  { accessorKey: 'email', header: 'Email', cell: ({ row }) => row.original.user.email },
  { id: 'actions' },
]
</script>

<template>
  <UModal v-model:open="open" title="Пользователи доски" class="max-w-xl">
    <template #body>
      <UFieldGroup v-if="canEdit" class="w-full">
        <Search v-model:value="picked" path="/users/search" :map-items="(u: User) => ({ label: u.name, value: u.id })"/>
        <UButton color="neutral" variant="subtle" icon="i-lucide-user-plus" @click="onPick" />
      </UFieldGroup>
      <UTable :data="members" :columns="memberColumns" :loading="membersLoading">
        <template v-if="canEdit" #actions-cell="{ row }">
          <UButton icon="i-lucide-user-minus" size="xs" variant="ghost" color="error" @click="removeUser(row.original.id)"/>
        </template>
      </UTable>
    </template>
  </UModal>
</template>
