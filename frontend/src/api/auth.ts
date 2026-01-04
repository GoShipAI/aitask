import { http } from '@/utils/request'
import type { LoginResult } from '@/types'

// 小程序登录
export function wechatLogin(code: string) {
  return http.post<LoginResult>('/auth/wechat/login', { code })
}

// 公众号 H5 登录
export function wechatH5Login(code: string) {
  return http.post<LoginResult>('/auth/wechat/h5/login', { code })
}

// 用户名密码注册
export function register(username: string, password: string, nickname?: string) {
  return http.post<LoginResult>('/auth/register', { username, password, nickname })
}

// 用户名密码登录
export function login(username: string, password: string) {
  return http.post<LoginResult>('/auth/login', { username, password })
}
