import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { User } from '@/types'
import { setToken, removeToken } from '@/utils/auth'

export const useUserStore = defineStore('user', () => {
  const user = ref<User | null>(null)
  const token = ref<string>('')

  function setUser(userData: User) {
    user.value = userData
  }

  function setUserToken(tokenValue: string) {
    token.value = tokenValue
    setToken(tokenValue)
  }

  function logout() {
    user.value = null
    token.value = ''
    removeToken()
  }

  return {
    user,
    token,
    setUser,
    setUserToken,
    logout
  }
})
