// 导入平台登录适配器
// #ifdef MP-WEIXIN
import { login as mpLogin } from '@/adapters/mp-login'
// #endif

// #ifdef H5
import { login as h5Login } from '@/adapters/h5-login'
// #endif

export function getToken(): string {
  return uni.getStorageSync('token') || ''
}

export function setToken(token: string): void {
  uni.setStorageSync('token', token)
}

export function removeToken(): void {
  uni.removeStorageSync('token')
}

export function isLoggedIn(): boolean {
  return !!getToken()
}

/**
 * 统一登录入口
 * @returns {Promise<LoginResult>} 返回登录成功的完整结果
 */
export async function login(): Promise<LoginResult> {
  // #ifdef MP-WEIXIN
  return await mpLogin()
  // #endif

  // #ifdef H5
  return await h5Login()
  // #endif

  // 可扩展其他平台
  throw new Error('当前平台未实现登录')
}
