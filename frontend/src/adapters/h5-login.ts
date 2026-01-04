import type { LoginResult } from '@/types'

/**
 * H5 登录适配器
 * 跳转到登录页面进行用户名密码登录
 */
export async function login(): Promise<LoginResult> {
    // 跳转到登录页面
    uni.redirectTo({
        url: '/pages/login/index'
    })

    // 返回一个永不 resolve 的 Promise，因为页面会跳转
    return new Promise(() => {})
}
