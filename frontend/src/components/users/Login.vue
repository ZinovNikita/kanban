<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const toast = useToast()
const router = useRouter()
const auth = useAuthStore()

const state = reactive({
  login: '',
  password: '',
})

const errors = reactive({
  login: '',
  password: '',
})

const submitting = ref(false)

function validate(): boolean {
  errors.login = ''
  errors.password = ''
  if (!state.login.trim()) {
    errors.login = 'Введите имя или email'
  }
  if (!state.password) {
    errors.password = 'Введите пароль'
  }
  return !errors.login && !errors.password
}

async function submit() {
  if (!validate()) return
  submitting.value = true
  try {
    await auth.login(state.login, state.password)
    router.push('/')
  } catch (e) {
    toast.add({
      title: 'Ошибка',
      description: (e as Error).message
    })
  } finally {
    submitting.value = false
  }
}
document.title = `Кабан | Вход`
</script>

<template>
  <div class="max-w-md mx-auto mt-16 px-4">
    <UCard>
      <template #header>
        <h2 class="text-xl font-semibold">Вход</h2>
      </template>

      <UForm :state="state" @submit="submit" class="space-y-4">
        <UFormField label="Имя или email" :error="errors.login">
          <UInput v-model="state.login" placeholder="ivanov или ivan@mail.ru" class="w-full" />
        </UFormField>

        <UFormField label="Пароль" :error="errors.password">
          <UInput v-model="state.password" type="password" class="w-full" />
        </UFormField>

        <UButton type="submit" block :loading="submitting">
          Войти
        </UButton>
      </UForm>

      <p class="mt-4 text-sm text-center text-muted">
        Нет аккаунта?
        <RouterLink to="/register" class="text-primary hover:underline">Зарегистрироваться</RouterLink>
      </p>
    </UCard>
  </div>
</template>
