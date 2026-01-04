<template>
  <view class="container">
    <!-- Tab Navigation -->
    <view class="tabs">
      <view
        class="tab-item"
        :class="{ active: currentTab === 'active' }"
        @click="currentTab = 'active'"
      >
        <text class="tab-text">进行中</text>
        <view class="tab-line" v-if="currentTab === 'active'"></view>
      </view>
      <view
        class="tab-item"
        :class="{ active: currentTab === 'completed' }"
        @click="currentTab = 'completed'"
      >
        <text class="tab-text">已完成</text>
        <view class="tab-line" v-if="currentTab === 'completed'"></view>
      </view>
    </view>

    <view v-if="loading" class="loading">
      <text>加载中...</text>
    </view>

    <view v-else-if="plans.length === 0" class="empty">
      <text class="empty-icon">📁</text>
      <text class="empty-text">暂无{{ currentTab === 'active' ? '进行中' : '已完成' }}的计划</text>
    </view>

    <view v-else class="plan-list">
      <view
        v-for="plan in plans"
        :key="plan.id"
        class="plan-item"
        @click="goToPlanDetail(plan.id)"
      >
        <view class="plan-header">
          <text class="plan-agent">{{ plan.agent?.name }}</text>
          <view class="plan-status" :class="`status-${plan.status}`">
            {{ getStatusText(plan.status) }}
          </view>
        </view>
        <text class="plan-desc">{{ plan.description }}</text>
        <view class="plan-footer">
          <text class="plan-date">
            {{ formatDate(plan.createdAt) }}
          </text>
          <text class="plan-tasks">{{ plan.tasks?.length || 0 }} 个任务</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
  import { ref, onMounted, watch } from 'vue'
  import { getPlanList } from '@/api/plan'
  import type { Plan } from '@/types'

  const plans = ref<Plan[]>([])
  const loading = ref(false)
  const currentTab = ref<'active' | 'completed'>('active')

  async function loadPlans() {
    loading.value = true
    try {
      plans.value = await getPlanList(currentTab.value)
    } catch (error) {
      console.error('Failed to load plans:', error)
    } finally {
      loading.value = false
    }
  }

  function getStatusText(status: string) {
    const statusMap: Record<string, string> = {
      active: '进行中',
      completed: '已完成',
      cancelled: '已取消',
    }
    return statusMap[status] || status
  }

  function formatDate(dateStr: string) {
    const date = new Date(dateStr)
    return `${date.getFullYear()}-${date.getMonth() + 1}-${date.getDate()}`
  }

  function goToPlanDetail(planId: number) {
    uni.navigateTo({
      url: `/subpackages/plan/detail/index?id=${planId}`,
    })
  }

  // Watch tab changes and reload plans
  watch(currentTab, () => {
    loadPlans()
  })

  onMounted(() => {
    loadPlans()
  })
</script>

<style scoped>
  .container {
    min-height: 100vh;
    background-color: #f5f5f5;
    padding-bottom: 30rpx;
  }

  /* Tabs Styles */
  .tabs {
    display: flex;
    background: #fff;
    padding: 0 30rpx;
    position: sticky;
    top: 0;
    z-index: 100;
    box-shadow: 0 2rpx 10rpx rgba(0, 0, 0, 0.05);
  }

  .tab-item {
    flex: 1;
    text-align: center;
    padding: 30rpx 0;
    position: relative;
    font-size: 28rpx;
    color: #666;
    transition: all 0.3s;
  }

  .tab-item.active {
    color: #667eea;
    font-weight: bold;
    font-size: 30rpx;
  }

  .tab-line {
    position: absolute;
    bottom: 0;
    left: 50%;
    transform: translateX(-50%);
    width: 40rpx;
    height: 4rpx;
    background: linear-gradient(90deg, #667eea 0%, #764ba2 100%);
    border-radius: 2rpx;
  }

  .loading {
    padding: 100rpx;
    text-align: center;
    color: #999;
  }

  .empty {
    padding: 100rpx;
    text-align: center;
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

  .plan-list {
    padding: 30rpx;
    padding-top: 30rpx;
  }

  .plan-item {
    background: #fff;
    border-radius: 16rpx;
    padding: 30rpx;
    margin-bottom: 20rpx;
  }

  .plan-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20rpx;
  }

  .plan-agent {
    font-size: 28rpx;
    color: #666;
  }

  .plan-status {
    padding: 8rpx 20rpx;
    border-radius: 20rpx;
    font-size: 24rpx;
    color: #fff;
  }

  .status-active {
    background-color: #2196f3;
  }

  .status-completed {
    background-color: #4caf50;
  }

  .status-cancelled {
    background-color: #9e9e9e;
  }

  .plan-desc {
    font-size: 30rpx;
    color: #333;
    line-height: 1.6;
    display: block;
    margin-bottom: 20rpx;
    overflow: hidden;
    text-overflow: ellipsis;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
  }

  .plan-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .plan-date,
  .plan-tasks {
    font-size: 24rpx;
    color: #999;
  }
</style>
