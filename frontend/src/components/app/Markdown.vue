<script setup lang="ts">
import { defineModel } from 'vue'
import type { EditorToolbarItem } from '@nuxt/ui'

const model = defineModel<string>({ required: true })

const toolbarItems: EditorToolbarItem[][] = [
  [{ kind: 'undo', icon: 'i-lucide-undo', tooltip: { text: 'Отменить' } },
   { kind: 'redo', icon: 'i-lucide-redo', tooltip: { text: 'Вернуть' } }],
  [{ icon: 'i-lucide-heading', tooltip: { text: 'Заголовки' }, content: { align: 'start' },
     items: [
       { kind: 'heading', level: 1, icon: 'i-lucide-heading-1', label: 'Заголовок 1' },
       { kind: 'heading', level: 2, icon: 'i-lucide-heading-2', label: 'Заголовок 2' },
       { kind: 'heading', level: 3, icon: 'i-lucide-heading-3', label: 'Заголовок 3' },
       { kind: 'heading', level: 4, icon: 'i-lucide-heading-4', label: 'Заголовок 4' },
     ] },
   { icon: 'i-lucide-list', tooltip: { text: 'Списки' }, content: { align: 'start' },
     items: [
       { kind: 'bulletList', icon: 'i-lucide-list', label: 'Маркированный' },
       { kind: 'orderedList', icon: 'i-lucide-list-ordered', label: 'Нумерованный' },
     ] },
   { kind: 'blockquote', icon: 'i-lucide-text-quote', tooltip: { text: 'Цитата' } },
   { kind: 'codeBlock', icon: 'i-lucide-square-code', tooltip: { text: 'Блок кода' } },
   { kind: 'horizontalRule', icon: 'i-lucide-separator-horizontal', tooltip: { text: 'Разделитель' } }],
  [{ kind: 'mark', mark: 'bold', icon: 'i-lucide-bold', tooltip: { text: 'Жирный' } },
   { kind: 'mark', mark: 'italic', icon: 'i-lucide-italic', tooltip: { text: 'Курсив' } },
   { kind: 'mark', mark: 'strike', icon: 'i-lucide-strikethrough', tooltip: { text: 'Зачёркнутый' } },
   { kind: 'mark', mark: 'code', icon: 'i-lucide-code', tooltip: { text: 'Код' } }],
  [{ kind: 'link', icon: 'i-lucide-link', tooltip: { text: 'Ссылка' } }],
]
</script>

<template>
  <UEditor v-model="model" v-slot="{ editor }" content-type="markdown"
    class="w-full min-h-[550px] border border-muted rounded-md">
    <UEditorToolbar :editor="editor" :items="toolbarItems" class="border-b border-muted"/>
  </UEditor>
</template>
