<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { api } from '@/api/client'

interface Group {
  id: string
  view_id: string
  name: string
  position: number
}

interface Task {
  id: string
  title: string
  description: string
  group_id: string
  executor_id?: string | null
  deadline?: string | null
}

const props = defineProps<{ group: Group }>()

const tasks = ref<Task[]>([])
const total = ref(0)
const loading = ref(false)
const serverError = ref('')

const editOpen = ref(false)
const addOpen = ref(false)
const newName = ref('')
const saving = ref(false)

async function load() {
  loading.value = true
  serverError.value = ''
  try {
    const resp = await api<{ items: Task[]; meta: { total: number } }>(
      `/tasks?group_id=${props.group.id}&sort=created_at&order=ASC`,
    )
    tasks.value = resp.items
    total.value = resp.meta.total
  } catch (e) {
    serverError.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

async function rename() {
  const name = newName.value.trim()
  if (!name || name === props.group.name) {
    editOpen.value = false
    return
  }
  saving.value = true
  try {
    await api(`/groups/${props.group.id}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name }),
    })
    editOpen.value = false
    props.group.name = name // или emit('renamed') и перезагрузка списка у родителя
  } catch (e) {
    serverError.value = (e as Error).message
  } finally {
    saving.value = false
  }
}

onMounted(load)

defineExpose({ reload: load })
</script>

<template>
  <UCard class="w-72 shrink-0">
    <template #header>
      <div class="flex items-center justify-between gap-2">
        <h2 class="font-medium truncate">{{ group.name }}</h2>
        <div class="flex items-center gap-1 shrink-0">
          <UBadge color="neutral" variant="soft">{{ total }}</UBadge>
          <UButton icon="i-lucide-pencil" size="xs" variant="ghost" @click="editOpen = true" />
        </div>
      </div>
    </template>

    <p v-if="serverError" class="text-sm text-red-500">{{ serverError }}</p>

    <div v-if="loading" class="space-y-2">
      <USkeleton class="h-16 w-full" />
      <USkeleton class="h-16 w-full" />
    </div>

    <div v-else-if="tasks.length" class="space-y-2">
      <UCard v-for="task in tasks" :key="task.id" variant="subtle" class="cursor-pointer">
        <p class="text-sm font-medium">{{ task.title }}</p>
        <p v-if="task.deadline" class="text-xs text-muted mt-1">
          до {{ new Date(task.deadline).toLocaleDateString('ru-RU') }}
        </p>
      </UCard>
    </div>

    <p v-else class="text-sm text-muted">Задач пока нет</p>
    <template #footer>
      <UButton block variant="outline" @click="addOpen = true">
        + Добавить карточку
      </UButton>
    </template>
  </UCard>

  <UModal v-model:open="editOpen" title="Переименовать колонку">
    <template #body>
      <UInput v-model="newName" placeholder="Название колонки" class="w-full" @keydown.enter="rename" />
    </template>
    <template #footer>
      <UButton variant="ghost" @click="editOpen = false">Отмена</UButton>
      <UButton :loading="saving" :disabled="!newName.trim()" @click="rename">Сохранить</UButton>
    </template>
  </UModal>
</template>
