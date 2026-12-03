<script setup lang="ts">
import type { ButtonProps } from '@nuxt/ui'
interface PageProps {
  links?: ButtonProps[]
  title?: string
  description?: string
}
const props = withDefaults(defineProps<PageProps>(), {
  links: () => [],
  title: '',
  description: '',
})
</script>
<template>
  <UPage>
    <UPageHeader
      :title="props.title"
      :description="props.description"
      :links="props.links"
      :ui="{root: 'relative py-0 pb-4' }"
    />
    <UPageBody :ui="{ base: 'mt-4 pb-0'}">
      <slot name="default"></slot>
    </UPageBody>
  </UPage>
</template>