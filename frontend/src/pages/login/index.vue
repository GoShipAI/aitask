<template>
  <view class="container">
    <view class="header">
      <image class="logo" src="https://saasjz.oss-cn-beijing.aliyuncs.com/aitask/logo.jpeg" mode="aspectFit" />
      <text class="title">AI Task</text>
      <text class="subtitle">智能任务管理</text>
    </view>

    <view class="form-container">
      <view class="tabs">
        <view
          class="tab"
          :class="{ active: mode === 'login' }"
          @click="mode = 'login'"
        >
          登录
        </view>
        <view
          class="tab"
          :class="{ active: mode === 'register' }"
          @click="mode = 'register'"
        >
          注册
        </view>
      </view>

      <view class="form">
        <view class="input-group">
          <text class="label">用户名</text>
          <input
            v-model="form.username"
            type="text"
            placeholder="请输入用户名"
            class="input"
            :maxlength="20"
          />
        </view>

        <view class="input-group">
          <text class="label">密码</text>
          <input
            v-model="form.password"
            type="password"
            placeholder="请输入密码"
            class="input"
            :maxlength="50"
          />
        </view>

        <view v-if="mode === 'register'" class="input-group">
          <text class="label">确认密码</text>
          <input
            v-model="form.confirmPassword"
            type="password"
            placeholder="请再次输入密码"
            class="input"
            :maxlength="50"
          />
        </view>

        <view v-if="mode === 'register'" class="input-group">
          <text class="label">昵称（可选）</text>
          <input
            v-model="form.nickname"
            type="text"
            placeholder="请输入昵称"
            class="input"
            :maxlength="50"
          />
        </view>

        <button
          class="submit-btn"
          :class="{ loading: submitting }"
          :disabled="submitting"
          @click="handleSubmit"
        >
          {{ submitting ? '请稍候...' : (mode === 'login' ? '登录' : '注册') }}
        </button>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { login, register } from '@/api/auth'
import { setToken } from '@/utils/auth'
import { useUserStore } from '@/stores/userStore'

const mode = ref<'login' | 'register'>('login')
const submitting = ref(false)

const form = reactive({
  username: '',
  password: '',
  confirmPassword: '',
  nickname: ''
})

const userStore = useUserStore()

function validateForm(): boolean {
  if (!form.username.trim()) {
    uni.showToast({ title: '请输入用户名', icon: 'none' })
    return false
  }
  if (form.username.length < 3) {
    uni.showToast({ title: '用户名至少3个字符', icon: 'none' })
    return false
  }
  if (!form.password) {
    uni.showToast({ title: '请输入密码', icon: 'none' })
    return false
  }
  if (form.password.length < 6) {
    uni.showToast({ title: '密码至少6个字符', icon: 'none' })
    return false
  }
  if (mode.value === 'register') {
    if (form.password !== form.confirmPassword) {
      uni.showToast({ title: '两次密码不一致', icon: 'none' })
      return false
    }
  }
  return true
}

async function handleSubmit() {
  if (!validateForm()) return

  submitting.value = true
  try {
    let result
    if (mode.value === 'login') {
      result = await login(form.username, form.password)
    } else {
      result = await register(form.username, form.password, form.nickname || undefined)
    }

    // 保存 token 和用户信息
    setToken(result.token)
    userStore.setUserToken(result.token)
    userStore.setUser(result.user)

    uni.showToast({
      title: mode.value === 'login' ? '登录成功' : '注册成功',
      icon: 'success'
    })

    // 跳转到首页
    setTimeout(() => {
      uni.switchTab({ url: '/pages/index/index' })
    }, 1000)
  } catch (error: any) {
    console.error('登录/注册失败:', error)
    uni.showToast({
      title: error.message || '操作失败',
      icon: 'none'
    })
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.container {
  min-height: 100vh;
  background: linear-gradient(180deg, #667eea 0%, #764ba2 100%);
  padding: 0 40rpx;
  display: flex;
  flex-direction: column;
}

.header {
  padding-top: 100rpx;
  text-align: center;
  margin-bottom: 60rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.logo {
  width: 160rpx;
  height: 160rpx;
  border-radius: 32rpx;
  margin-bottom: 30rpx;
  box-shadow: 0 8rpx 24rpx rgba(0, 0, 0, 0.2);
}

.title {
  font-size: 56rpx;
  font-weight: bold;
  color: #fff;
  display: block;
  margin-bottom: 12rpx;
}

.subtitle {
  font-size: 32rpx;
  color: rgba(255, 255, 255, 0.8);
}

.form-container {
  background: #fff;
  border-radius: 24rpx;
  padding: 40rpx;
  box-shadow: 0 8rpx 32rpx rgba(0, 0, 0, 0.1);
}

.tabs {
  display: flex;
  margin-bottom: 40rpx;
  border-bottom: 2rpx solid #f0f0f0;
}

.tab {
  flex: 1;
  text-align: center;
  padding: 24rpx 0;
  font-size: 32rpx;
  color: #999;
  position: relative;
  transition: all 0.3s ease;
}

.tab.active {
  color: #667eea;
  font-weight: bold;
}

.tab.active::after {
  content: '';
  position: absolute;
  bottom: -2rpx;
  left: 50%;
  transform: translateX(-50%);
  width: 60rpx;
  height: 4rpx;
  background: linear-gradient(90deg, #667eea 0%, #764ba2 100%);
  border-radius: 2rpx;
}

.form {
  display: flex;
  flex-direction: column;
  gap: 32rpx;
}

.input-group {
  display: flex;
  flex-direction: column;
  gap: 12rpx;
}

.label {
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
}

.input {
  height: 88rpx;
  background: #f8f9fa;
  border-radius: 12rpx;
  padding: 0 24rpx;
  font-size: 30rpx;
  color: #333;
  border: 2rpx solid transparent;
  transition: all 0.3s ease;
}

.input:focus {
  border-color: #667eea;
  background: #fff;
}

.submit-btn {
  margin-top: 20rpx;
  height: 96rpx;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 48rpx;
  color: #fff;
  font-size: 34rpx;
  font-weight: bold;
  border: none;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.3s ease;
}

.submit-btn:active {
  transform: scale(0.98);
  opacity: 0.9;
}

.submit-btn.loading {
  opacity: 0.7;
}

.submit-btn[disabled] {
  opacity: 0.7;
}
</style>
