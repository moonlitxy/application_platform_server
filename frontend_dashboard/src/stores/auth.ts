import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { User } from '@/types/user'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(localStorage.getItem('token'))
  const oauthToken = ref<string | null>(localStorage.getItem('oauth_token'))
  const user = ref<User | null>(null)

  const isAuthenticated = computed(() => !!token.value && !!oauthToken.value)

  const setTokens = (jwtToken: string, oauthAccessToken: string) => {
    token.value = jwtToken
    oauthToken.value = oauthAccessToken
    localStorage.setItem('token', jwtToken)
    localStorage.setItem('oauth_token', oauthAccessToken)
  }

  const setUser = (userData: User) => {
    user.value = userData
  }

  const logout = () => {
    token.value = null
    oauthToken.value = null
    user.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('oauth_token')
  }

  return {
    token,
    oauthToken,
    user,
    isAuthenticated,
    setTokens,
    setUser,
    logout
  }
})