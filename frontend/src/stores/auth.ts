import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { apiRequest } from '../api/client'
import { PRIVACY_POLICY_VERSION } from '../data/legal'
import type { User } from '../types'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const token = ref<string | null>(localStorage.getItem('nekohub_token'))
  const initialized = ref(false)

  const isLoggedIn = computed(() => !!token.value && !!user.value)
  const isAdmin = computed(() => user.value?.role === 'admin')
  const canUpload = computed(() => !!user.value && user.value.is_verified && !user.value.is_banned)
  const needsPrivacyConsent = computed(() => {
    if (!isLoggedIn.value || !user.value) return false
    if (typeof user.value.needs_privacy_consent === 'boolean') {
      return user.value.needs_privacy_consent
    }
    const required = user.value.privacy_policy_required_version || PRIVACY_POLICY_VERSION
    return (user.value.privacy_policy_version || '') !== required
  })

  function setSession(newToken: string, newUser: User) {
    token.value = newToken
    user.value = newUser
    localStorage.setItem('nekohub_token', newToken)
  }

  function setUser(nextUser: User) {
    user.value = nextUser
  }

  function logout() {
    token.value = null
    user.value = null
    localStorage.removeItem('nekohub_token')
  }

  async function fetchMe() {
    if (!token.value) {
      initialized.value = true
      return
    }
    try {
      const res = await apiRequest<{ user: User }>('/api/auth/me')
      user.value = res.user
    } catch {
      logout()
    } finally {
      initialized.value = true
    }
  }

  async function agreePrivacy(version?: string) {
    const targetVersion = version || user.value?.privacy_policy_required_version || PRIVACY_POLICY_VERSION
    const res = await apiRequest<{ user: User }>('/api/auth/privacy/agree', {
      method: 'POST',
      body: JSON.stringify({ version: targetVersion }),
    })
    user.value = res.user
    return res.user
  }

  return {
    user,
    token,
    initialized,
    isLoggedIn,
    isAdmin,
    canUpload,
    needsPrivacyConsent,
    setSession,
    setUser,
    logout,
    fetchMe,
    agreePrivacy,
  }
})
