<script setup lang="ts" generic="T extends Record<string, any>">
import { ref, watch, computed } from 'vue'
import { api } from '@/api/client'

const props = withDefaults(defineProps<{
  path: string,
  mapItems: (item: T) => SearchItem
  class?: string
}>(),{
  class: 'w-full min-w-40'
})

const value = defineModel<SearchItem | null>('value')
const q = ref('')
const items = ref<SearchItem[]>([])
const loading = ref(false)
let timer: ReturnType<typeof setTimeout> | null = null

const boundValue = computed({
	get: () => value.value ?? undefined,
	set: (v: SearchItem | undefined) => { value.value = v ?? null },
})

watch(q, (val) => {
  if (timer) clearTimeout(timer)
  if (!val) {
    items.value = []
    return
  }
  timer = setTimeout(async () => {
    loading.value = true
    try {
      const res = await api<{ items: T[] }>(`${props.path}?q=${encodeURIComponent(val)}`)
      items.value = res.items.map(props.mapItems)
    } finally {
      loading.value = false
    }
  }, 300)
})

watch(
  value,
  (val) => {
		if (!val) {
			q.value = ''
			items.value = []
			if (value.value !== null)
        value.value = null
		}
    else if(!items.value.some(i => i.value === val.value))
      items.value = [val, ...items.value]
  },
  { immediate: true },
)
</script>
<template>
  <USelectMenu v-model="boundValue" v-model:search-term="q" searchable :class="props.class"
    :items="items" :loading="loading" icon="i-lucide-search"
  />
</template>
