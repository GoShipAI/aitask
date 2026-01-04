import type { ApiResponse } from '@/types'
import { login as authLogin, setToken } from '@/utils/auth'

const baseURL = import.meta.env.VITE_API_BASE_URL || 'http://127.0.0.1:9527/api'

interface RequestOptions {
  url: string
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  data?: any
  header?: Record<string, string>
}

export function request<T = any>(options: RequestOptions): Promise<T> {
  const token = uni.getStorageSync('token')

  return new Promise((resolve, reject) => {
    uni.request({
      url: baseURL + options.url,
      method: options.method || 'GET',
      data: options.data,
      timeout: 300000, // 5分钟超时，适应大模型调用
      header: {
        'Content-Type': 'application/json',
        Authorization: token ? `Bearer ${token}` : '',
        ...options.header,
      },
      success: res => {
        const response = res.data as ApiResponse<T>

        if (response.code === 0) {
          resolve(response.data as T)
        } else if (response.code === 401) {
          // 未登录处理 - 先清除 token
          uni.removeStorageSync('token')

          // #ifdef MP-WEIXIN
          // 小程序使用底部轻量提示
          uni.showActionSheet({
            itemList: ['立即登录', '取消'],
            itemColor: '#007AFF',
            success: async (res) => {
              if (res.tapIndex === 0) {
                try {
                  // 直接调用登录函数
                  const result = await authLogin()
                  setToken(result.token)
                  // 登录成功后可以考虑重新发起原请求
                  uni.showToast({
                    title: '登录成功',
                    icon: 'success'
                  })
                } catch (error) {
                  console.error('登录失败:', error)
                }
              }
            }
          })
          // #endif

          // #ifdef H5
          // H5：清除 token 后直接触发登录流程
          authLogin().then(result => {
            if (result && result.token) {
              setToken(result.token)
              // 登录成功后刷新当前页面
              window.location.reload()
            }
          }).catch(error => {
            console.error('H5 登录失败:', error)
          })
          // #endif

          reject(new Error(response.msg))
        } else {
          uni.showToast({
            title: response.msg || '请求失败',
            icon: 'none',
          })
          reject(new Error(response.msg))
        }
      },
      fail: err => {
        uni.showToast({
          title: '网络请求失败',
          icon: 'none',
        })
        reject(err)
      },
    })
  })
}

export const http = {
  get<T = any>(url: string, data?: any) {
    return request<T>({ url, method: 'GET', data })
  },

  post<T = any>(url: string, data?: any) {
    return request<T>({ url, method: 'POST', data })
  },

  put<T = any>(url: string, data?: any) {
    return request<T>({ url, method: 'PUT', data })
  },

  delete<T = any>(url: string, data?: any) {
    return request<T>({ url, method: 'DELETE', data })
  },
}
