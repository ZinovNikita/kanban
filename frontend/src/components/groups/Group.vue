<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { api } from '@/api/client'
import TaskCreate from '../tasks/Create.vue';
import TaskShow from '../tasks/Show.vue';

const toast = useToast()
const props = defineProps<{ group: Group }>()

const tasks = ref<Task[]>([])
const selectedTask = ref<Task>()
const total = ref(0)
const loading = ref(false)

const editOpen = ref(false)
const newName = ref('')
const saving = ref(false)

const addOpen = ref(false)
const showOpen = ref(false)

async function load() {
  loading.value = true
  try {
    const resp = await api<{ items: Task[] }>(
      `/tasks?group_id=${props.group.id}`,
    )
    tasks.value = resp.items
    total.value = resp.items?.length || 0
  } catch (e) {
    toast.add({
      title: 'Ошибка',
      description: (e as Error).message
    })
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
    toast.add({
      title: 'Ошибка',
      description: (e as Error).message
    })
  } finally {
    saving.value = false
  }
}

function openTask(task: Task) {
  selectedTask.value = task
  showOpen.value = true
}

onMounted(load)
defineExpose({ reload: load })
</script>

<template>
  <UCard class="w-72 shrink-0 m-2" :ui="{body: 'sm:px-4 sm:py-2 px-4 py-2'}">
    <template #header>
      <div class="flex items-center justify-between gap-2">
        <div class="flex items-start gap-1 shrink-0">
          <h2 class="font-medium truncate">{{ group.name }}</h2>
          <UTooltip text="Изменить колонку">
            <UButton icon="i-lucide-pencil" size="xs" variant="ghost"
              @click="editOpen = true" />
          </UTooltip>
        </div>
        <div class="flex items-end gap-1 shrink-0">
          <UBadge color="neutral" variant="soft">{{ total }}</UBadge>
          <UTooltip text="Добавить карточку">
            <UButton icon="i-lucide-clipboard-plus" size="xs" variant="ghost"
              @click="addOpen = true" />
          </UTooltip>
        </div>
      </div>
    </template>

    <div v-if="loading" class="space-y-2">
      <USkeleton class="h-16 w-full" />
      <USkeleton class="h-16 w-full" />
    </div>
    <UScrollArea v-else-if="tasks.length" orientation="vertical" :ui="{root: 'w-full h-full', viewport: 'h-full'}">
      <UCard v-for="task in tasks" :key="task.id" variant="subtle"
        :ui="{root: 'cursor-pointer my-2', body: 'sm:px-2 sm:p-2 p-2'}"
        @click="openTask(task)">
        <p class="text-sm font-medium">{{ task.title }}</p>
        <p v-if="task.deadline" class="text-xs text-muted mt-1">
          до {{ new Date(task.deadline).toLocaleDateString('ru-RU') }}
        </p>
      </UCard>
    </UScrollArea>
    <p v-else class="text-sm text-muted">Задач пока нет</p>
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

  <TaskCreate v-model:open="addOpen" :group-id="group.id" :ui="{ content: 'max-w-4xl' }"/>
  <TaskShow v-model:open="showOpen" :task="selectedTask" />

</template>
