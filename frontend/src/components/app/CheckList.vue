<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
const props = withDefaults(defineProps<{
	canEdit?: boolean
	canCheck?: boolean
}>(), {
	canEdit: true,
	canCheck: true,
})
const value = defineModel<CheckListItem[]>('value')

const items1 = computed<string[]>(() => {
  if (!Array.isArray(value.value))
    return []
  return value.value.map(e => e.text)
})
const newItem = ref<string>()
const checked = ref<string[]>()
if (!Array.isArray(value.value))
  checked.value = []
else
  checked.value = value.value.filter(e => e.done).map(e => e.text)

watch(checked, (checked) => {
  if (!checked || !Array.isArray(value.value))
    return
  value.value = value.value.map(e => ({...e, done: checked.includes(e.text) }))
})
function addItem() {
  if (newItem.value && newItem.value.length > 0 && Array.isArray(value.value))
    value.value.push({ text: newItem.value, done: false })
}
function removeItem(oldText: string) {
  if (!Array.isArray(value.value))
    return
  const i = value.value.findIndex(e => e.text === oldText)
  if (i >= 0 && i < value.value.length)
    value.value.splice(i,1)
}
function renameItem(oldText: string, newText: string) {
  if (!Array.isArray(value.value))
    return
  const item = value.value.find(e => e.text === oldText)
  if (item)
    item.text = newText
}
</script>

<template>
  <UCheckboxGroup v-model="checked" :items="items1" :disabled="!canCheck">
    <template #label="{ item }: any">
      <UInput v-if="canCheck && canEdit" :model-value="item.value" :ui="{ trailing: 'pr-0.5' }"
        @update:model-value="renameItem(item.value, $event)">
        <template #trailing>
          <UButton variant="link" size="sm" icon="i-lucide-list-x" @click="removeItem(item.value)"/>
        </template>
      </UInput>
      <span v-else>{{ item.value }}</span>
    </template>
    <template v-if="canEdit" #legend>
      <UInput v-model="newItem" placeholder="Добавить пункт" :ui="{ trailing: 'pr-0.5' }">
        <template #trailing>
          <UButton variant="link" size="sm" icon="i-lucide-list-plus"
            :disabled="!newItem || newItem.length === 0" @click="addItem"/>
        </template>
      </UInput>
    </template>
  </UCheckboxGroup>
</template>