import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '@/api/client'

export interface AuthResponce {
  user: User
  inbox_group_id?: string
  inbox_view_id?: string
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const inbox_group_id = ref<string>()
  const inbox_view_id = ref<string>()
  // кука HttpOnly недоступна JS, поэтому факт авторизации узнаём у бэкенда
  const initialized = ref(false)

  async function fetchMe() {
    try {
      const res = await api<AuthResponce>('/users/me')
      user.value = res.user
      inbox_group_id.value = res.inbox_group_id
      inbox_view_id.value = res.inbox_view_id
    } catch {
      user.value = null // 401 — не авторизован
    } finally {
      initialized.value = true
    }
  }

  async function login(loginValue: string, password: string) {
    const res = await api<AuthResponce>('/users/login', {
      method: 'POST',
      body: JSON.stringify({ login: loginValue, password }),
    })
    user.value = res.user
    await fetchMe()
  }

  async function register(name: string, email: string, password: string) {
    await api('/users/register', {
      method: 'POST',
      body: JSON.stringify({ name, email, password }),
    })
    // после регистрации сразу логинимся — удобнее, чем заставлять вводить ещё раз
    await login(email, password)
  }

  async function logout() {
    try {
      await api('/users/logout', { method: 'POST' })
    } finally {
      user.value = null
    }
  }

  return { user, inbox_group_id, inbox_view_id, initialized, fetchMe, login, register, logout }
})
