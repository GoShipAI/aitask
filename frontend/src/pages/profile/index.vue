<template>
  <view class="container">
    <view class="profile-header">
      <image class="avatar" :src="user?.avatar || defaultAvatar" mode="aspectFill" />
      <text class="nickname">{{ user?.nickname || '' }}</text>
    </view>

    <!-- My Plans Section -->
    <view class="plans-section">
      <view class="section-header">
        <text class="section-title">我的计划</text>
        <text v-if="plans.length > 3" class="view-more" @click="goToPlans">
          查看更多计划 ›
        </text>
      </view>

      <view v-if="loading" class="loading">
        <text>加载中...</text>
      </view>

      <view v-else-if="displayPlans.length === 0" class="empty-plans">
        <text class="empty-icon">📁</text>
        <text class="empty-text">暂无计划</text>
      </view>

      <view v-else class="plan-cards">
        <view
          v-for="plan in displayPlans"
          :key="plan.id"
          class="plan-card"
          @click="goToPlanDetail(plan.id)"
        >
          <view class="card-header">
            <text class="plan-name">{{ plan.agent?.name || '未知计划' }}</text>
            <view class="plan-status" :class="`status-${plan.status}`">
              {{ getStatusText(plan.status) }}
            </view>
          </view>

          <text class="plan-desc">{{ plan.description }}</text>

          <view class="plan-date">
            <text class="date-label">📅</text>
            <text class="date-text">{{ formatDateRange(plan) }}</text>
          </view>

          <view class="completion-section">
            <view class="completion-header">
              <text class="completion-label">完成度</text>
              <text class="completion-rate">{{ getCompletionRate(plan) }}</text>
            </view>
            <view class="progress-bar">
              <view
                class="progress-fill"
                :style="{ width: getCompletionPercent(plan) + '%' }"
              ></view>
            </view>
          </view>
        </view>
      </view>
    </view>

    <!-- Logout Button at Bottom -->
    <view class="logout-section" v-if="user">
      <button class="logout-btn" @click="handleLogout">退出登录</button>
    </view>
  </view>
</template>

<script setup lang="ts">
  import { ref, computed, onMounted } from 'vue'
  import { onShow } from '@dcloudio/uni-app'
  // Fixed imports with correct paths
  import { DEFAULT_AVATAR_URL } from '../../config/constants'
  import { useUserStore } from '../../stores/userStore'
  import { useAuth } from '../../hooks/useAuth'
  import { getPlanList } from '../../api/plan'
  import type { Plan } from '../../types/index'

  const userStore = useUserStore()
  const { logout } = useAuth()

  const user = computed(() => userStore.user)
  // 使用全局常量作为默认头像
  const defaultAvatar = DEFAULT_AVATAR_URL

  const plans = ref<Plan[]>([])
  const loading = ref(false)

  // Display only first 3 plans
  const displayPlans = computed(() => {
    return plans.value.slice(0, 3)
  })

  // Load plans (only active/in-progress plans)
  async function loadPlans() {
    loading.value = true
    try {
      plans.value = await getPlanList('active')
    } catch (error) {
      console.error('Failed to load plans:', error)
      // Use empty array on error
      plans.value = []
    } finally {
      loading.value = false
    }
  }

  // Get plan status text
  function getStatusText(status: string) {
    const statusMap: Record<string, string> = {
      active: '进行中',
      completed: '已完成',
      cancelled: '已取消',
    }
    return statusMap[status] || status
  }

  // Format date range
  function formatDateRange(plan: Plan) {
    const startDate = new Date(plan.createdAt)
    const startStr = `${startDate.getFullYear()}-${String(startDate.getMonth() + 1).padStart(
      2,
      '0'
    )}-${String(startDate.getDate()).padStart(2, '0')}`

    if (plan.completedAt) {
      const endDate = new Date(plan.completedAt)
      const endStr = `${endDate.getFullYear()}-${String(endDate.getMonth() + 1).padStart(
        2,
        '0'
      )}-${String(endDate.getDate()).padStart(2, '0')}`
      return `${startStr} - ${endStr}`
    }

    return `${startStr} - 进行中`
  }

  // Calculate completion rate
  function getCompletionRate(plan: Plan) {
    if (!plan.tasks || plan.tasks.length === 0) {
      return '0/0'
    }

    const completedCount = plan.tasks.filter(t => t.status === 'completed').length
    const totalCount = plan.tasks.length

    return `${completedCount}/${totalCount}`
  }

  // Calculate completion percentage
  function getCompletionPercent(plan: Plan) {
    if (!plan.tasks || plan.tasks.length === 0) {
      return 0
    }

    const completedCount = plan.tasks.filter(t => t.status === 'completed').length
    const totalCount = plan.tasks.length

    return Math.round((completedCount / totalCount) * 100)
  }

  function goToPlans() {
    uni.navigateTo({
      url: '/subpackages/plan/list/index',
    })
  }

  function goToPlanDetail(planId: number) {
    uni.navigateTo({
      url: `/subpackages/plan/detail/index?id=${planId}`,
    })
  }

  function handleLogout() {
    uni.showModal({
      title: '提示',
      content: '确定要退出登录吗？',
      success: res => {
        if (res.confirm) {
          logout()
        }
      },
    })
  }

  onShow(() => {
    loadPlans()
  })
</script>

<style scoped>
  .container {
    min-height: 100vh;
    background-color: #f5f5f5;
    padding-bottom: 40rpx;
  }

  .profile-header {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    padding: 80rpx 0 60rpx;
    display: flex;
    flex-direction: column;
    align-items: center;
  }

  .avatar {
    width: 140rpx;
    height: 140rpx;
    border-radius: 70rpx;
    border: 4rpx solid rgba(255, 255, 255, 0.3);
    margin-bottom: 20rpx;
  }

  .nickname {
    font-size: 32rpx;
    color: #fff;
    font-weight: bold;
  }

  /* Plans Section */
  .plans-section {
    margin: 30rpx;
  }

  .section-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 24rpx;
  }

  .section-title {
    font-size: 36rpx;
    font-weight: bold;
    color: #333;
  }

  .view-more {
    font-size: 26rpx;
    color: #667eea;
    font-weight: 500;
  }

  .loading {
    text-align: center;
    padding: 60rpx 0;
    color: #999;
    font-size: 28rpx;
  }

  .empty-plans {
    text-align: center;
    padding: 80rpx 0;
  }

  .empty-icon {
    font-size: 100rpx;
    display: block;
    margin-bottom: 20rpx;
  }

  .empty-text {
    font-size: 28rpx;
    color: #999;
  }

  /* Plan Cards */
  .plan-cards {
    display: flex;
    flex-direction: column;
    gap: 24rpx;
  }

  .plan-card {
    background: #fff;
    border-radius: 20rpx;
    padding: 30rpx;
    box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.08);
    transition: all 0.3s ease;
    position: relative;
    overflow: hidden;
  }

  .plan-card::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 6rpx;
    background: linear-gradient(90deg, #667eea 0%, #764ba2 100%);
  }

  .plan-card:active {
    transform: translateY(-4rpx);
    box-shadow: 0 8rpx 24rpx rgba(0, 0, 0, 0.12);
  }

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 16rpx;
  }

  .plan-name {
    font-size: 32rpx;
    font-weight: bold;
    color: #333;
    flex: 1;
  }

  .plan-status {
    padding: 6rpx 16rpx;
    border-radius: 16rpx;
    font-size: 22rpx;
    color: #fff;
    font-weight: 500;
  }

  .status-active {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  }

  .status-completed {
    background: linear-gradient(135deg, #4caf50 0%, #81c784 100%);
  }

  .status-cancelled {
    background: #9e9e9e;
  }

  .plan-desc {
    font-size: 26rpx;
    color: #666;
    line-height: 1.6;
    display: block;
    margin-bottom: 20rpx;
    overflow: hidden;
    text-overflow: ellipsis;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
  }

  .plan-date {
    display: flex;
    align-items: center;
    gap: 8rpx;
    margin-bottom: 20rpx;
  }

  .date-label {
    font-size: 24rpx;
  }

  .date-text {
    font-size: 24rpx;
    color: #999;
  }

  /* Completion Section */
  .completion-section {
    margin-top: 20rpx;
  }

  .completion-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12rpx;
  }

  .completion-label {
    font-size: 26rpx;
    color: #666;
    font-weight: 500;
  }

  .completion-rate {
    font-size: 26rpx;
    color: #667eea;
    font-weight: bold;
  }

  .progress-bar {
    width: 100%;
    height: 16rpx;
    background: #f0f0f0;
    border-radius: 8rpx;
    overflow: hidden;
  }

  .progress-fill {
    height: 100%;
    background: linear-gradient(90deg, #667eea 0%, #764ba2 100%);
    border-radius: 8rpx;
    transition: width 0.5s ease;
  }

  /* Logout Section */
  .logout-section {
    margin: 40rpx 30rpx 20rpx;
  }

  .logout-btn {
    width: 100%;
    height: 88rpx;
    line-height: 88rpx;
    background: #fff;
    color: #ff4444;
    border-radius: 44rpx;
    font-size: 30rpx;
    font-weight: 500;
    border: 2rpx solid #ff4444;
    box-shadow: 0 4rpx 12rpx rgba(255, 68, 68, 0.15);
    transition: all 0.3s ease;
  }

  .logout-btn:active {
    background: #ff4444;
    color: #fff;
    transform: scale(0.98);
  }
</style>
