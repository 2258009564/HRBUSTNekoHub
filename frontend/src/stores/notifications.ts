import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { apiRequest } from '../api/client'
import type { NotificationSummary } from '../types'
import { useAuthStore } from './auth'

export const useNotificationStore = defineStore('notifications', () => {
  const unreadNotifications = ref(0)
  const unreadAnnouncements = ref(0)
  const loading = ref(false)
  let pollTimer: number | null = null

  const totalUnread = computed(() => unreadNotifications.value + unreadAnnouncements.value)

  async function fetchSummary() {
    const auth = useAuthStore()
    if (!auth.isLoggedIn) {
      reset()
      return
    }
    if (loading.value) return
    loading.value = true
    try {
      const res = await apiRequest<NotificationSummary>('/api/notifications/summary', {
        skipUnauthorized: true,
      })
      unreadNotifications.value = res.unread_notifications ?? 0
      unreadAnnouncements.value = res.unread_announcements ?? 0
    } catch {
      // 静默忽略，避免后台轮询打扰用户
    } finally {
      loading.value = false
    }
  }

  function reset() {
    unreadNotifications.value = 0
    unreadAnnouncements.value = 0
  }

  function startPolling() {
    if (pollTimer !== null) return
    pollTimer = window.setInterval(() => {
      if (document.visibilityState === 'visible') {
        void fetchSummary()
      }
    }, 60_000)
  }

  function stopPolling() {
    if (pollTimer !== null) {
      window.clearInterval(pollTimer)
      pollTimer = null
    }
  }

  return {
    unreadNotifications,
    unreadAnnouncements,
    totalUnread,
    loading,
    fetchSummary,
    reset,
    startPolling,
    stopPolling,
  }
})
