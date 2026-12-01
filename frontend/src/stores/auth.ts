import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '@/api/client'

export interface CurrentUser {
  id: string
  name: string
  email: string
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<CurrentUser | null>(null)
  // кука HttpOnly недоступна JS, поэтому факт авторизации узнаём у бэкенда
  const initialized = ref(false)

  async function fetchMe() {
    try {
      const res = await api<{ user: CurrentUser }>('/users/me')
      user.value = res.user
    } catch {
      user.value = null // 401 — не авторизован
    } finally {
      initialized.value = true
    }
  }

  async function login(loginValue: string, password: string) {
    const res = await api<{ user: CurrentUser }>('/users/login', {
      method: 'POST',
      body: JSON.stringify({ login: loginValue, password }),
    })
    user.value = res.user
  }

  async function register(name: string, email: string, password: string) {
    await api('/users/register', {
      method: 'POST',
      body: JSON.stringify({ name, email, password }),
    })
    // после регистрации сразу логинимся — удобнее, чем заставлять вводить ещё раз
    await login(name, password)
  }

  async function logout() {
    try {
      await api('/users/logout', { method: 'POST' })
    } finally {
      user.value = null
    }
  }

  return { user, initialized, fetchMe, login, register, logout }
})
