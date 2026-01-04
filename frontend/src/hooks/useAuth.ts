import { ref } from 'vue'
import { login as authLogin } from '@/utils/auth'
import { useUserStore } from '@/stores/userStore'

export function useAuth() {
  const loading = ref(false)
  const userStore = useUserStore()

  async function login() {
    loading.value = true
    try {
      // 使用统一登录服务
      const result = await authLogin()

      // 保存token和用户信息到store
      userStore.setUserToken(result.token)
      userStore.setUser(result.user)

      uni.showToast({
        title: '登录成功',
        icon: 'success'
      })

      return { token: result.token, user: result.user }
    } catch (error: any) {
      uni.showToast({
        title: error.message || '登录失败',
        icon: 'none'
      })
      throw error
    } finally {
      loading.value = false
    }
  }

  function logout() {
    userStore.logout()
    uni.reLaunch({
      url: '/pages/index/index'
    })
  }

  return {
    loading,
    login,
    logout
  }
}
