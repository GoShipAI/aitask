<script setup lang="ts">
import { onLaunch, onShow, onHide } from '@dcloudio/uni-app'
import { login as authLogin, setToken } from '@/utils/auth'
import { useUserStore } from '@/stores/userStore'

onLaunch(() => {
  console.log('App Launch')
  
  // #ifdef MP-WEIXIN
  // 小程序静默登录
  silentLogin()
  // #endif
})

// 小程序静默登录函数
async function silentLogin() {
  try {
    const userStore = useUserStore()
    const result = await authLogin()
    setToken(result.token)
    userStore.setUserToken(result.token)
    userStore.setUser(result.user)
    console.log('小程序静默登录成功')
  } catch (error) {
    console.log('小程序静默登录失败:', error)
    // 静默登录失败不提示用户，保持正常使用
  }
}

onShow(() => {
  console.log('App Show')
})

onHide(() => {
  console.log('App Hide')
})
</script>

<style>
/* 全局样式 */
page {
  background-color: #f5f5f5;
}
</style>
