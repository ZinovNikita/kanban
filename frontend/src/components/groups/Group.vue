<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import { VueDraggable } from 'vue-draggable-plus'
import { api } from '@/api/client'
import { wsBus } from '@/api/wsBus.ts';
import TaskCreate from '@/components/tasks/Create.vue';
import TaskShow from '@/components/tasks/Show.vue';


const toast = useToast()
const props = defineProps<{
  group: Group,
  canEdit: boolean
}>()

const tasks = ref<Task[]>([])
const selectedTask = ref<Task>()
const loading = ref(false)

const editOpen = ref(false)
const newName = ref('')
const saving = ref(false)

const addOpen = ref(false)
const showOpen = ref(false)

const offMove = wsBus.on('task_moved', (payload: { task_id: string, group_id: string, message: string }) => {
  if (payload.group_id === props.group.id) {
    load()
    toast.add({
      title: 'Внесены изменения',
      description: payload.message
    })
  }
})

const total = computed(() => {
  return tasks.value && tasks.value.length || 0
})

async function load() {
  loading.value = true
  try {
    const resp = await api<{ items: Task[] }>(
      `/tasks?group_id=${props.group.id}`,
    )
    tasks.value = resp.items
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

async function saveTask({data, oldIndex, newIndex}: {data: Task, oldIndex: number, newIndex: number}) {
  try {
    if (typeof newIndex !== 'number' || !Array.isArray(tasks.value) || tasks.value.length === 0)
      return
    if (data.group_id !== props.group.id || oldIndex !== newIndex) {
      let prev_id, next_id
      const tnext = tasks.value[newIndex + 1], tprev = tasks.value[newIndex - 1]
      if(tnext)
        next_id = tnext.id
      if(tprev)
        prev_id = tprev.id
      await api(`/tasks/${data.id}/move`, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          group_id: props.group.id,
          next_id,
          prev_id
        })
      })
    }
  } catch (e) {
    console.log(e)
    toast.add({
      title: 'Ошибка',
      description: (e as Error).message
    })
  } finally {
    saving.value = false
  }
}

onMounted(load)
onUnmounted(() => { offMove() })
defineExpose({ reload: load })
</script>

<template>
  <UCard class="w-72 shrink-0 m-2" :ui="{ body: 'sm:px-4 sm:py-2 px-4 py-2 h-full' }">
    <template #header>
      <div class="flex items-center justify-between gap-2">
        <div class="flex items-start gap-1 shrink-0">
          <h2 class="font-medium truncate">{{ group.name }}</h2>
          <UTooltip v-if="canEdit" text="Изменить колонку">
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

    <UScrollArea orientation="vertical" :ui="{root: 'w-full h-full', viewport: 'h-full'}">
      <VueDraggable v-model="tasks" group="tasks" ghost-class="opacity-30" class="h-full"
        :animation="150" @add="saveTask" @end="saveTask">
        <UCard v-for="task in tasks" :key="task.id" variant="subtle"
          :ui="{root: 'cursor-pointer my-2', body: 'sm:px-2 sm:p-2 p-2'}"
          @click="openTask(task)">
          <p class="text-sm font-medium">{{ task.title }}</p>
          <p v-if="task.deadline" class="text-xs text-muted mt-1">
            до {{ new Date(task.deadline).toLocaleDateString('ru-RU') }}
          </p>
        </UCard>
      </VueDraggable>
    </UScrollArea>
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
