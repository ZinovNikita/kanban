<script setup lang="ts">
import { ref } from 'vue'
import { api } from '@/api/client'
import Markdown from '@/components/app/Markdown.vue'
import Search from '@/components/app/Search.vue'

const toast = useToast()
const props = defineProps<{
  groupId: string
}>()
const open = defineModel<boolean>('open', { required: true })
const newTitle = ref('')
const newDescription = ref('')
const newDeadline = ref('')
const checklist = ref<CheckListItem[]>([])
const tags = ref<string[]>([])
const newExecutor = ref<SearchItem|undefined>()
const saving = ref(false)

const emit = defineEmits<{
  created: [value: boolean]
}>()

async function addTask() {
  const title = newTitle.value.trim()
  if (!title) return

  saving.value = true
  try {
    await api('/tasks', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        group_id: props.groupId,
        title,
        tags: tags.value,
        checklist: checklist.value,
        description: newDescription.value.trim(),
        executor_id: newExecutor.value?.value,
        deadline: newDeadline.value ? new Date(newDeadline.value).toISOString() : null,
      }),
    })
    open.value = false
    newTitle.value = ''
    newDescription.value = ''
    newDeadline.value = ''
    emit('created', true)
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
  <UModal v-model:open="open" title="Новая задача" :ui="{ content: 'max-w-4xl' }">
    <template #body>
      <UFormField label="Название задачи" required>
        <UInput v-model="newTitle" class="w-full" @keydown.enter="addTask"/>
      </UFormField>
      <UFormField label="Описание">
        <Markdown v-model="newDescription"/>
      </UFormField>
      <UFormField label="Исполнитель">
        <Search v-model:value="newExecutor" path="/users/search" :map-items="(u: User) => ({ label: u.name, value: u.id })"/>
      </UFormField>
      <UFormField label="Крайний срок">
        <UInput v-model="newDeadline" type="date" class="w-full"/>
      </UFormField>
      <UFormField label="Чеклист">
        <CheckList v-model:value="checklist" :can-check="true" :can-edit="true"/>
      </UFormField>
      <UFormField label="Теги">
        <UInputTags v-model="tags" class="w-full" />
      </UFormField>
    </template>
    <template #footer>
      <UButton variant="ghost" @click="open = false">Отмена</UButton>
      <UButton :loading="saving" :disabled="!newTitle.trim()" @click="addTask">Создать</UButton>
    </template>
  </UModal>
</template>