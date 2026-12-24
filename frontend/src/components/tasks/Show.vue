<script setup lang="ts">
import { ref, watch, onUnmounted } from 'vue'
import type { TimelineItem } from '@nuxt/ui'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api/client'
import { onWs } from '@/api/ws'
import Markdown from '@/components/app/Markdown.vue'
import Search from '@/components/app/Search.vue'
import CheckList from '@/components/app/CheckList.vue'

const toast = useToast()
const auth = useAuthStore()

const props = defineProps<{
  task?: Task
}>()

const emit = defineEmits<{
	'task-changed': [task: Task]
}>()

const open = defineModel<boolean>('open', { required: true })
const task = ref<Task>({} as Task)
const executorItem = ref<SearchItem>()
const deadline = ref('')
const loading = ref(false)
const canEdit = ref(false)
const isCreatedBy = ref(false)
const comments = ref<TimelineItem[]>([])
const history = ref<TimelineItem[]>([])

const commentsLoading = ref(false)
const newComment = ref('')
const sendingComment = ref(false)
const saving = ref(false)

const files = ref<Attachment[]>([])
const uploadFile = ref<File>()

const tabs = [
  {
    label: 'Описание',
    icon: 'i-lucide-info',
    slot: 'task'
  },
  {
    label: 'Комментарии',
    icon: 'i-lucide-message-square-more',
    slot: 'comments'
  },
  {
    label: 'История',
    icon: 'i-lucide-history',
    slot: 'history'
  }
]

watch(open, async (isOpen) => {
  if (!isOpen || !props.task) return
  task.value = props.task
  executorItem.value = undefined
  deadline.value = (task.value.deadline || '').substring(0,10)
  if (task.value.executor) {
    executorItem.value = {
      label: task.value.executor.name,
      value: task.value.executor.id
    }
  }
  isCreatedBy.value = task.value.created_by_id === auth.user?.id
  canEdit.value = isCreatedBy.value || task.value.executor_id === auth.user?.id
  await loadAttachments()
  await loadComments()
  await loadHistory()
})

const offComment = onWs('comment_created', (c: Comment) => {
  if (c.task_id === task.value?.id) {
    loadComments()
  }
})

async function editTask() {
  try {
    await api(`/tasks/${task.value?.id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        title: task.value.title,
        description: task.value.description,
        executor_id: executorItem.value?.value ?? null,
        deadline: deadline.value ? new Date(deadline.value).toISOString() : null,
        tags: task.value.tags,
        checklist: task.value.checklist,
      }),
    })
    emit('task-changed', task.value)
    toast.add({
      title: 'Сохранено',
      description: `Сохранено успешно`
    })
  } catch (e) {
    toast.add({
      title: 'Ошибка',
      description: (e as Error).message
    })
  } finally {
    saving.value = false
  }
}
async function loadAttachments() {
  try {
    files.value = await api<Attachment[]>(`/attachments/Task/${props.task?.id}`)
  } catch (e) {
    toast.add({ title: 'Ошибка', description: (e as Error).message })
  }
}
async function uploadAttachment() {
  if (!uploadFile.value || !task.value) return
  try {
    const body = new FormData()
    body.append('file', uploadFile.value)
    await api(`/attachments/Task/${task.value.id}`, {
      method: 'POST',
      body
    })
    uploadFile.value = undefined
    await loadAttachments()
  } catch (e) {
    toast.add({
      title: 'Ошибка',
      description: (e as Error).message
    })
  }
}
async function downloadAttachment(f: Attachment) {
  window.open(`/api/attachments/download/${f.id}`)
}
async function removeAttachment(f: Attachment) {
  try {
    const res = await api(`/attachments/remove/${f.id}`, { method: 'DELETE' })
    uploadFile.value = undefined
    await loadAttachments()
  } catch (e) {
    toast.add({
      title: 'Ошибка',
      description: (e as Error).message
    })
  }
}
async function loadComments() {
  commentsLoading.value = true
  try {
    const resp = await api<{ items: Comment[] }>(`/comments?task_id=${props.task?.id}`)
    
    comments.value = resp.items.map((c: Comment) => {
      return {
        title: c.created_by?.name ?? '—',
        description: c.comment,
        date: new Date(c.created_at).toLocaleString(),
        avatar: {
          alt: c.created_by?.name ?? '—'
        }
      } as TimelineItem
    })
  } catch (e) {
    toast.add({ title: 'Ошибка', description: (e as Error).message })
  } finally {
    commentsLoading.value = false
  }
}
async function loadHistory() {
  try {
    const resp = await api<{ items: Audit[] }>(`/audit/Task/${props.task?.id}`)
    history.value = resp.items.map((c: Audit) => {
      return {
        title: c.created_by?.name ?? '—',
        description: c.action,
        date: new Date(c.created_at).toLocaleString(),
        avatar: {
          alt: c.created_by?.name ?? '—'
        }
      } as TimelineItem
    })
  } catch (e) {
    toast.add({ title: 'Ошибка', description: (e as Error).message })
  }
}
async function addComment() {
  const comment = newComment.value.trim()
  if (!comment) return

  sendingComment.value = true
  try {
    await api(`/comments`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        task_id: task.value?.id,
        comment
      }),
    })
    newComment.value = ''
    await loadComments()
  } catch (e) {
    toast.add({
      title: 'Ошибка',
      description: (e as Error).message
    })
  } finally {
    sendingComment.value = false
  }
}

onUnmounted(() => { offComment() })

</script>
<template>
  <UModal v-model:open="open" :title="task?.title" :ui="{ content: 'max-w-6xl min-h-xl' }">
    <template #body>
      <UIcon v-if="loading" name="i-lucide-loader-circle" class="animate-spin size-6" />
      <UTabs v-else-if="task" :items="tabs">
        <template #task>
          <UFormField label="Название" required>
            <UInput v-model="task.title" class="w-full" :disabled="!canEdit"/>
          </UFormField>
          <UFormField v-if="task.description" label="Описание">
            <Markdown :model-value="task.description" :disabled="!canEdit"/>
          </UFormField>
          <div class="grid grid-cols-2 gap-4">
            <UFormField label="Исполнитель">
              <Search v-model:value="executorItem" :disabled="!canEdit" path="/users/search" :map-items="(u: User) => ({ label: u.name, value: u.id })"/>
            </UFormField>
            <UFormField label="Крайний срок">
              <UInput v-model="deadline" type="date" class="w-full"/>
            </UFormField>
          </div>
          <UFormField label="Чеклист">
            <CheckList v-model:value="task.checklist" :can-check="canEdit" :can-edit="isCreatedBy"/>
          </UFormField>
          <UFormField label="Теги">
            <UInputTags v-model="task.tags" class="w-full" />
          </UFormField>
          <UFormField label="Вложения">
            <div class="flex flex-wrap gap-2 items-center">
              <UChatAttachment v-for="(f, i) of files" :key="'file-' + i"
                :name="f.file_name" :type="f.mime_type" removable size="xs"
                @remove="() => { removeAttachment(f) }"
                @click="(e: MouseEvent) => {
                  if ((e.target as HTMLElement).closest('button'))
                    return
                  downloadAttachment(f)
                }"
              />
            </div>
            <div class="flex flex-wrap gap-2 items-center mt-2">
              <UFileUpload v-model="uploadFile" variant="button" :file-image="false" icon="i-lucide-paperclip" class="w-40"/>
              <UButton v-if="uploadFile" icon="i-lucide-upload" @click="uploadAttachment"/>
            </div>
          </UFormField>
        </template>
        <template #comments>
          <UChatPrompt v-if="canEdit" v-model="newComment" :autofocus="false" class="w-full mb-2" @submit="addComment"
            placeholder="Написать комментарий…">
            <template #footer>
              <UChatPromptSubmit size="sm" />
            </template>
          </UChatPrompt>
          <UTimeline :items="comments" class="w-full"
            :ui="{
              date: 'float-end ms-1',
              description: 'px-3 py-2 ring ring-default mt-2 rounded-md text-default'
            }">
          </UTimeline>
        </template>
        <template #history>
          <UTimeline :items="history" class="w-full"
            :ui="{
              date: 'float-end ms-1',
              description: 'px-3 py-2 ring ring-default mt-2 rounded-md text-default'
            }">
          </UTimeline>
        </template>
      </UTabs>
    </template>
    <template #footer>
      <UButton variant="ghost" @click="open = false">Закрыть</UButton>
      <UButton v-if="canEdit" :loading="saving" @click="editTask">Сохранить</UButton>
    </template>
  </UModal>
</template>
