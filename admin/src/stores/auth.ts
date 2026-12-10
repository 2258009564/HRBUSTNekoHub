import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { apiRequest } from '../api/client'
import type { User } from '../types'

export const useAdminAuthStore = defineStore('adminAuth', () => {
  const user = ref<User | null>(null)
  const token = ref<string | null>(localStorage.getItem('nekohub_admin_token'))
  const initialized = ref(false)

  const isAdmin = computed(() => !!token.value && user.value?.role === 'admin')

  function setSession(newToken: string, newUser: User) {
    token.value = newToken
    user.value = newUser
    localStorage.setItem('nekohub_admin_token', newToken)
  }

  function setUser(newUser: User) {
    user.value = newUser
  }

  function logout() {
    token.value = null
    user.value = null
    localStorage.removeItem('nekohub_admin_token')
  }

  async function fetchMe() {
    if (!token.value) {
      initialized.value = true
      return
    }
    try {
      const res = await apiRequest<{ user: User }>('/api/auth/me')
      if (res.user.role !== 'admin') {
        logout()
      } else {
        user.value = res.user
      }
    } catch {
      logout()
    } finally {
      initialized.value = true
    }
  }

  return {
    user,
    token,
    initialized,
    isAdmin,
    setSession,
    setUser,
    logout,
    fetchMe,
  }
})
