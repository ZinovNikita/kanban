<script setup lang="ts" generic="T extends Record<string, any>">
import { ref, watch } from 'vue'
import { api } from '@/api/client'

const props = defineProps<{
  path: string,
  value?: SearchItem,
  mapItems: (item: T) => SearchItem
}>()
const value = defineModel<SearchItem|undefined>('value', { required: true })
const q = ref('')
const items = ref<SearchItem[]>([])
const loading = ref(false)
let timer: ReturnType<typeof setTimeout> | null = null

watch(q, (val) => {
  if (timer) clearTimeout(timer)
  if (!val) {
    items.value = []
    return
  }
  timer = setTimeout(async () => {
    loading.value = true
    try {
      const res = await api<{ items: T[] }>(`${props.path}?q=${encodeURI(val)}`)
      items.value = res.items.map(props.mapItems)
    } finally {
      loading.value = false
    }
  }, 300)
})

watch(
  () => props.value,
  (val) => {
    if (val && !items.value.some(i => i.value === val.value)) {
      items.value = [val, ...items.value]
    }
  },
  { immediate: true },
)
</script>
<template>
  <USelectMenu v-model="value" v-model:search-term="q" searchable class="w-full"
    :items="items" :loading="loading" :display-value="() => value?.label ?? ''"
  />
</template>
