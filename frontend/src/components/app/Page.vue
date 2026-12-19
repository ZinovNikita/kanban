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
      :ui="{root: 'relative py-0 pb-4' }">
			<template #links>
        <slot name="custom-links"/>
				<UButton v-for="(link, i) in props.links" :key="i" v-bind="link" color="neutral" variant="outline" />
      </template>
    </UPageHeader>
    <UPageBody :ui="{ base: 'mt-4 pb-0'}">
      <slot name="default"/>
    </UPageBody>
  </UPage>
</template>