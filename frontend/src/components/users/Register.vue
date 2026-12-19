<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '@/api/client'

const toast = useToast()
const router = useRouter()

const state = reactive({
  name: '',
  email: '',
  password: '',
  confirmPassword: '',
})

const errors = reactive({
  name: '',
  email: '',
  password: '',
  confirmPassword: '',
})

const submitting = ref(false)

function validate(): boolean {
  errors.name = ''
  errors.email = ''
  errors.password = ''
  errors.confirmPassword = ''

  if (state.name.trim().length < 3) {
    errors.name = 'Имя — минимум 3 символа'
  }
  if (!/^\S+@\S+\.\S+$/.test(state.email)) {
    errors.email = 'Некорректный email'
  }
  if (state.password.length < 8) {
    errors.password = 'Пароль — минимум 8 символов'
  }
  if (state.password !== state.confirmPassword) {
    errors.confirmPassword = 'Пароли не совпадают'
  }

  return !errors.name && !errors.email && !errors.password && !errors.confirmPassword
}

async function submit() {
  if (!validate()) return

  submitting.value = true
  try {
    await api('/users', {
      method: 'POST',
      body: JSON.stringify({
        name: state.name.trim(),
        email: state.email.trim(),
        password: state.password,
      }),
    })
    router.push('/login')
  } catch (e) {
    toast.add({
      title: 'Ошибка',
      description: (e as Error).message
    })
  } finally {
    submitting.value = false
  }
}
document.title = `Кабан | Регистрация`
</script>
<template>
  <div class="max-w-md mx-auto mt-16 px-4">
    <UCard>
      <template #header>
        <h2 class="text-xl font-semibold">Регистрация</h2>
      </template>

      <UForm :state="state" @submit="submit" class="space-y-4">
        <UFormField label="Имя" :error="errors.name">
          <UInput v-model="state.name" placeholder="ivanov" class="w-full" />
        </UFormField>

        <UFormField label="Email" :error="errors.email">
          <UInput v-model="state.email" type="email" placeholder="ivan@mail.ru" class="w-full" />
        </UFormField>

        <UFormField label="Пароль" :error="errors.password">
          <UInput v-model="state.password" type="password" class="w-full" />
        </UFormField>

        <UFormField label="Повторите пароль" :error="errors.confirmPassword">
          <UInput v-model="state.confirmPassword" type="password" class="w-full" />
        </UFormField>

        <UButton type="submit" block :loading="submitting">
          Зарегистрироваться
        </UButton>
      </UForm>

      <p class="mt-4 text-sm text-center text-muted">
        Уже есть аккаунт?
        <RouterLink to="/login" class="text-primary hover:underline">Войти</RouterLink>
      </p>
    </UCard>
  </div>
</template>
