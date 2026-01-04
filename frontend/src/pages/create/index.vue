<template>
  <view class="container">
    <!-- 页面标题和提示语 -->
    <view class="header">
      <text class="title">AI 智能专家</text>
      <text class="subtitle">选择专属智能体，开启高效任务创建之旅</text>
    </view>

    <!-- 智能体列表 -->
    <view class="agent-list">
      <view
        v-for="agent in agents"
        :key="agent.id"
        class="agent-card"
        @click="selectAgent(agent)"
      >
        <!-- 背景装饰 -->
        <view class="card-bg">
          <view class="bg-circle circle-1"></view>
          <view class="bg-circle circle-2"></view>
        </view>

        <!-- 卡片内容 -->
        <view class="card-content">
          <!-- 左侧：头像 -->
          <view class="avatar-container">
            <view class="avatar">
              <text class="avatar-text">{{ agent.name.substring(0, 2) }}</text>
            </view>
            <view class="avatar-glow"></view>
          </view>

          <!-- 右侧：信息 -->
          <view class="info-container">
            <view class="name-row">
              <text class="agent-name">{{ agent.name }}</text>
              <view class="model-badge">
                <text class="model-text">{{ agent.modelName }}</text>
              </view>
            </view>

            <text class="agent-description">{{ agent.description }}</text>

            <view class="stats-row">
              <view class="stat-item">
                <text class="stat-icon">🎯</text>
                <text class="stat-text">已使用 {{ agent.usageCount || 0 }} 次</text>
              </view>
              <view class="arrow-icon">
                <text class="arrow">→</text>
              </view>
            </view>
          </view>
        </view>
      </view>
    </view>

    <!-- 加载状态 -->
    <view v-if="loading" class="loading-container">
      <text class="loading-text">加载中...</text>
    </view>

    <!-- 空状态 -->
    <view v-if="!loading && agents.length === 0" class="empty-container">
      <text class="empty-text">暂无可用智能体</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { getAgentList } from '@/api/agent'
import { isLoggedIn } from '@/utils/auth'
import type { Agent } from '@/types'

const agents = ref<Agent[]>([])
const loading = ref(false)

async function loadAgents() {
  loading.value = true
  try {
    agents.value = await getAgentList()
  } catch (error) {
    console.error('Failed to load agents:', error)
    uni.showToast({
      title: '加载失败',
      icon: 'none'
    })
  } finally {
    loading.value = false
  }
}

function selectAgent(agent: Agent) {
  // 检查是否已登录，未登录则跳转登录页
  // #ifdef H5
  if (!isLoggedIn()) {
    uni.navigateTo({
      url: '/pages/login/index'
    })
    return
  }
  // #endif

  // 导航到任务创建页面，传递智能体ID
  uni.navigateTo({
    url: `/pages/create/task?agentId=${agent.id}`
  })
}

onShow(() => {
  console.log('[AI专家] onShow 触发')
  console.log('[AI专家] 开始加载智能体列表')
  loadAgents()
})
</script>

<style scoped>
.container {
  min-height: 100vh;
  background: linear-gradient(180deg, #0f172a 0%, #1e293b 100%);
  padding: 0 0 30rpx 0;
}

/* 头部 */
.header {
  padding: 60rpx 40rpx 40rpx;
  text-align: center;
}

.title {
  font-size: 48rpx;
  font-weight: bold;
  color: #fff;
  display: block;
  margin-bottom: 20rpx;
  letter-spacing: 2rpx;
}

.subtitle {
  font-size: 28rpx;
  color: rgba(255, 255, 255, 0.7);
  display: block;
  line-height: 1.6;
}

/* 智能体列表 */
.agent-list {
  padding: 0 30rpx;
}

.agent-card {
  position: relative;
  margin-bottom: 30rpx;
  border-radius: 24rpx;
  overflow: hidden;
  background: linear-gradient(135deg, rgba(99, 102, 241, 0.1) 0%, rgba(168, 85, 247, 0.1) 100%);
  border: 2rpx solid rgba(139, 92, 246, 0.3);
  backdrop-filter: blur(10rpx);
  transition: all 0.3s ease;
}

.agent-card:active {
  transform: scale(0.98);
}

/* 背景装饰 */
.card-bg {
  position: absolute;
  width: 100%;
  height: 100%;
  overflow: hidden;
  pointer-events: none;
}

.bg-circle {
  position: absolute;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(139, 92, 246, 0.4) 0%, transparent 70%);
  filter: blur(40rpx);
}

.circle-1 {
  width: 200rpx;
  height: 200rpx;
  top: -50rpx;
  right: -50rpx;
}

.circle-2 {
  width: 150rpx;
  height: 150rpx;
  bottom: -30rpx;
  left: -30rpx;
  background: radial-gradient(circle, rgba(59, 130, 246, 0.3) 0%, transparent 70%);
}

/* 卡片内容 */
.card-content {
  position: relative;
  display: flex;
  align-items: flex-start;
  padding: 30rpx;
}

/* 头像 */
.avatar-container {
  position: relative;
  margin-right: 24rpx;
  flex-shrink: 0;
}

.avatar {
  width: 100rpx;
  height: 100rpx;
  border-radius: 20rpx;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  z-index: 2;
  border: 3rpx solid rgba(255, 255, 255, 0.2);
}

.avatar-text {
  font-size: 36rpx;
  font-weight: bold;
  color: #fff;
}

.avatar-glow {
  position: absolute;
  width: 100%;
  height: 100%;
  border-radius: 20rpx;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  filter: blur(20rpx);
  opacity: 0.6;
  z-index: 1;
}

/* 信息区域 */
.info-container {
  flex: 1;
  min-width: 0;
}

.name-row {
  display: flex;
  align-items: center;
  margin-bottom: 12rpx;
}

.agent-name {
  font-size: 32rpx;
  font-weight: bold;
  color: #fff;
  margin-right: 16rpx;
}

.model-badge {
  padding: 6rpx 16rpx;
  border-radius: 8rpx;
  background: rgba(139, 92, 246, 0.2);
  border: 1rpx solid rgba(139, 92, 246, 0.4);
}

.model-text {
  font-size: 22rpx;
  color: #c4b5fd;
}

.agent-description {
  font-size: 26rpx;
  color: rgba(255, 255, 255, 0.7);
  line-height: 1.6;
  display: block;
  margin-bottom: 20rpx;
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.stats-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.stat-item {
  display: flex;
  align-items: center;
}

.stat-icon {
  font-size: 28rpx;
  margin-right: 8rpx;
}

.stat-text {
  font-size: 24rpx;
  color: rgba(255, 255, 255, 0.6);
}

.arrow-icon {
  width: 48rpx;
  height: 48rpx;
  border-radius: 50%;
  background: rgba(139, 92, 246, 0.2);
  display: flex;
  align-items: center;
  justify-content: center;
}

.arrow {
  font-size: 32rpx;
  color: #a78bfa;
  font-weight: bold;
}

/* 加载状态 */
.loading-container {
  padding: 100rpx 0;
  text-align: center;
}

.loading-text {
  font-size: 28rpx;
  color: rgba(255, 255, 255, 0.6);
}

/* 空状态 */
.empty-container {
  padding: 100rpx 0;
  text-align: center;
}

.empty-text {
  font-size: 28rpx;
  color: rgba(255, 255, 255, 0.6);
}
</style>
