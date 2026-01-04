import { wechatLogin } from '@/api/auth'
import type { LoginResult } from '@/types'

/**
 * 微信小程序登录适配器
 * @returns {Promise<LoginResult>} 返回登录成功的完整结果
 */
export async function login(): Promise<LoginResult> {
    try {
        // 获取微信登录凭证
        const { code } = await uni.login({
            provider: 'weixin'
        })

        if (!code) {
            throw new Error('获取登录凭证失败')
        }

        // 调用后端微信登录接口
        const result = await wechatLogin(code)

        return result
    } catch (error: any) {
        console.error('微信小程序登录失败:', error)
        throw new Error(error.message || '微信登录失败')
    }
}
