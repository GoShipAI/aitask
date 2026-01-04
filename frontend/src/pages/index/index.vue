<template>
  <view class="container">
    <view class="header">
      <view class="date-selector">
        <view class="date-nav" @click="prevDay">
          <text class="nav-icon">‹</text>
        </view>
        <view class="date-display">
          <text class="date-text">{{ formatDate(currentDate) }}</text>
          <text class="day-status" :class="dayStatusClass">{{ dayStatusText }}</text>
        </view>
        <view class="date-nav" @click="nextDay">
          <text class="nav-icon">›</text>
        </view>
      </view>

      <view v-if="totalCount > 0" class="stats">
        <text class="stats-text">完成 {{ completedCount }}/{{ totalCount }}</text>
        <view class="progress-bar">
          <view class="progress-fill" :style="{ width: progressPercent + '%' }"></view>
        </view>
      </view>
    </view>

    <view class="content">
      <view v-if="loading" class="loading">
        <text>加载中...</text>
      </view>

      <view v-else-if="planGroups.length === 0" class="empty">
        <text class="empty-icon">📝</text>
        <text class="empty-text">这天暂无任务</text>
        <button v-if="!isPastDate" class="create-btn" @click="goToCreate">创建任务</button>
      </view>

      <view v-else class="plan-list">
        <view v-for="group in planGroups" :key="group.plan.id" class="plan-group">
          <view class="plan-header" @click="togglePlan(group.plan.id)">
            <view class="plan-info">
              <view class="plan-title-row">
                <text class="plan-agent">{{ group.plan.agent?.name || '未知助手' }}</text>
                <text class="plan-stats">
                  {{ getPlanCompletedCount(group) }}/{{ group.tasks.length }}
                </text>
              </view>
              <text class="plan-desc">{{ group.plan.description }}</text>
            </view>
            <view
              class="expand-icon"
              :class="{ expanded: expandedPlanIds.includes(group.plan.id) }"
            >
              <text>›</text>
            </view>
          </view>

          <view v-if="expandedPlanIds.includes(group.plan.id)" class="task-list">
            <view
              v-for="task in group.tasks"
              :key="task.id"
              class="task-item"
              :class="{ completed: task.status === 'completed' }"
            >
              <view class="task-checkbox" @click.stop="toggleTask(task)">
                <view v-if="task.status === 'completed'" class="checkbox-checked">✓</view>
                <view v-else class="checkbox-unchecked"></view>
              </view>

              <view class="task-content" @click="toggleTaskExpand(task.id)">
                <view class="task-title-row">
                  <text v-if="task.type" class="task-type-tag">{{ task.type }}</text>
                  <text class="task-title">{{ task.title }}</text>
                  <text v-if="task.executeAt" class="task-execute-time">{{ task.executeAt }}</text>
                </view>
                <view v-if="task.description" class="task-desc-wrapper">
                  <text class="task-desc" :class="{ expanded: expandedTaskIds.includes(task.id) }">
                    {{ task.description }}
                  </text>
                  <text v-if="isDescriptionLong(task.description)" class="expand-hint">
                    {{ expandedTaskIds.includes(task.id) ? '收起' : '展开' }}
                  </text>
                </view>
                <!-- Steps 展示 -->
                <view v-if="task.steps && task.steps.length > 0" class="task-steps">
                  <view v-for="(step, index) in task.steps" :key="index" class="step-item">
                    <view class="step-number">{{ index + 1 }}</view>
                    <view class="step-content">
                      <text class="step-name">{{ step.name }}</text>
                      <text v-if="step.description" class="step-desc">{{ step.description }}</text>
                    </view>
                  </view>
                </view>
              </view>
            </view>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
  import { ref, computed, watch } from 'vue'
import { onShow } from '@dcloudio/uni-app'
  import { getTaskList, updateTaskStatus } from '@/api/task'
  import { isLoggedIn } from '@/utils/auth'
  import type { Task, PlanGroup } from '@/types'


  const currentDate = ref(new Date())
  const planGroups = ref<PlanGroup[]>([])
  const loading = ref(false)
  const expandedTaskIds = ref<number[]>([]) // 记录展开的任务ID
  const expandedPlanIds = ref<number[]>([]) // 记录展开的计划ID

  // 计算所有任务总数和完成数
  const totalCount = computed(() => {
    return planGroups.value.reduce((sum, group) => sum + group.tasks.length, 0)
  })

  const completedCount = computed(() => {
    return planGroups.value.reduce((sum, group) => {
      return sum + group.tasks.filter(t => t.status === 'completed').length
    }, 0)
  })

  const progressPercent = computed(() => {
    if (totalCount.value === 0) return 0
    return Math.round((completedCount.value / totalCount.value) * 100)
  })

  // 判断当前日期是否是过去的日期
  const isPastDate = computed(() => {
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    const selectedDate = new Date(currentDate.value)
    selectedDate.setHours(0, 0, 0, 0)
    return selectedDate.getTime() < today.getTime()
  })

  // 获取计划的完成任务数
  function getPlanCompletedCount(group: PlanGroup): number {
    return group.tasks.filter(t => t.status === 'completed').length
  }

  // 判断描述是否过长（超过50个字符认为过长）
  function isDescriptionLong(description: string): boolean {
    return description.length > 50
  }

  // 切换计划展开/收起状态
  function togglePlan(planId: number) {
    const index = expandedPlanIds.value.indexOf(planId)
    if (index > -1) {
      // 已展开，收起
      expandedPlanIds.value.splice(index, 1)
    } else {
      // 未展开，展开
      expandedPlanIds.value.push(planId)
    }
  }

  // 切换任务展开/收起状态
  function toggleTaskExpand(taskId: number) {
    const index = expandedTaskIds.value.indexOf(taskId)
    if (index > -1) {
      // 已展开，收起
      expandedTaskIds.value.splice(index, 1)
    } else {
      // 未展开，展开
      expandedTaskIds.value.push(taskId)
    }
  }

  // 计算当天状态
  const dayStatusText = computed(() => {
    if (totalCount.value === 0) return '无任务'
    if (completedCount.value === totalCount.value) return '已完成'
    return '进行中'
  })

  const dayStatusClass = computed(() => {
    if (totalCount.value === 0) return 'status-empty'
    if (completedCount.value === totalCount.value) return 'status-completed'
    return 'status-pending'
  })

  // 格式化日期显示
  function formatDate(date: Date): string {
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    const targetDate = new Date(date)
    targetDate.setHours(0, 0, 0, 0)

    const diffTime = targetDate.getTime() - today.getTime()
    const diffDays = Math.round(diffTime / (1000 * 60 * 60 * 24))

    if (diffDays === 0) return '今天'
    if (diffDays === -1) return '昨天'
    if (diffDays === 1) return '明天'

    const month = date.getMonth() + 1
    const day = date.getDate()
    const weekdays = ['日', '一', '二', '三', '四', '五', '六']
    const weekday = weekdays[date.getDay()]

    return `${month}月${day}日 周${weekday}`
  }

  // 获取日期的偏移量（相对于今天）
  function getDateOffsetDays(date: Date): number {
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    const targetDate = new Date(date)
    targetDate.setHours(0, 0, 0, 0)

    const diffTime = targetDate.getTime() - today.getTime()
    return Math.round(diffTime / (1000 * 60 * 60 * 24))
  }

  // 上一天
  function prevDay() {
    const newDate = new Date(currentDate.value)
    newDate.setDate(newDate.getDate() - 1)
    currentDate.value = newDate
  }

  // 下一天
  function nextDay() {
    const newDate = new Date(currentDate.value)
    newDate.setDate(newDate.getDate() + 1)
    currentDate.value = newDate
  }

  // 监听日期变化，重新加载任务
  watch(currentDate, () => {
    loadTasks()
  })

  // H5 端登录检查
  // #ifdef H5
  function checkH5Login(): boolean {
    console.log('[首页] H5 检查登录状态, isLoggedIn:', isLoggedIn())
    if (!isLoggedIn()) {
      console.log('[首页] 未登录，跳转到登录页')
      uni.redirectTo({
        url: '/pages/login/index'
      })
      return false
    }
    return true
  }
  // #endif

  onShow(() => {
    console.log('[首页] onShow 触发')

    // #ifdef H5
    // H5 端需要先检查登录
    const loggedIn = checkH5Login()
    if (!loggedIn) {
      console.log('[首页] H5 登录检查未通过，跳转登录页')
      return
    }
    // #endif

    console.log('[首页] 开始加载任务列表')
    loadTasks()
  })

  async function loadTasks() {
    try {
      loading.value = true

      const dateStr = currentDate.value.toISOString().split('T')[0]
      // 后端直接返回按计划分组的数据
      planGroups.value = await getTaskList(dateStr)
      // 默认展开所有计划
      expandedPlanIds.value = planGroups.value.map(g => g.plan.id)
    } catch (error) {
      console.error('Failed to load tasks:', error)
      uni.showToast({
        title: '加载失败',
        icon: 'none',
      })
    } finally {
      loading.value = false
    }
  }

  async function toggleTask(task: Task) {
    const newStatus = task.status === 'completed' ? 'pending' : 'completed'

    try {
      // 真实接口模式
      await updateTaskStatus(task.id, newStatus)
      task.status = newStatus
      if (newStatus === 'completed') {
        task.completedAt = new Date().toISOString()
      } else {
        task.completedAt = undefined
      }

      uni.showToast({
        title: newStatus === 'completed' ? '已完成' : '已取消完成',
        icon: 'success',
      })
    } catch (error) {
      console.error('Failed to update task:', error)
      uni.showToast({
        title: '操作失败',
        icon: 'none',
      })
    }
  }

  function goToCreate() {
    uni.switchTab({
      url: '/pages/create/index',
    })
  }
</script>

<style scoped>
  .container {
    min-height: 100vh;
    background: linear-gradient(180deg, #e0f2fe 0%, #f1f5f9 100%);
    padding-bottom: 120rpx;
  }

  .header {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    padding: 40rpx 30rpx;
    box-shadow: 0 4rpx 12rpx rgba(102, 126, 234, 0.2);
  }

  .date-selector {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 30rpx;
  }

  .date-nav {
    width: 60rpx;
    height: 60rpx;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgba(255, 255, 255, 0.2);
    border-radius: 50%;
    cursor: pointer;
    transition: all 0.2s ease;
  }

  .date-nav:active {
    background: rgba(255, 255, 255, 0.3);
    transform: scale(0.95);
  }

  .nav-icon {
    font-size: 48rpx;
    color: #fff;
    font-weight: 300;
    line-height: 1;
  }

  .date-display {
    flex: 1;
    text-align: center;
    display: flex;
    flex-direction: column;
    gap: 8rpx;
  }

  .date-text {
    font-size: 40rpx;
    font-weight: bold;
    color: #fff;
  }

  .day-status {
    font-size: 24rpx;
    padding: 4rpx 16rpx;
    border-radius: 12rpx;
    display: inline-block;
    font-weight: 500;
  }

  .status-empty {
    background: rgba(255, 255, 255, 0.2);
    color: rgba(255, 255, 255, 0.8);
  }

  .status-completed {
    background: #fff;
    color: #4caf50;
  }

  .status-pending {
    background: #fff;
    color: #667eea;
  }

  .stats {
    display: flex;
    flex-direction: column;
    gap: 10rpx;
  }

  .stats-text {
    font-size: 28rpx;
    color: rgba(255, 255, 255, 0.9);
  }

  .progress-bar {
    width: 100%;
    height: 12rpx;
    background: rgba(255, 255, 255, 0.2);
    border-radius: 6rpx;
    overflow: hidden;
  }

  .progress-fill {
    height: 100%;
    background: linear-gradient(90deg, #667eea 0%, #764ba2 100%);
    border-radius: 6rpx;
    transition: width 0.3s ease;
  }

  .content {
    padding: 20rpx;
  }

  .loading {
    text-align: center;
    padding: 100rpx 0;
    color: #999;
    font-size: 28rpx;
  }

  .empty {
    text-align: center;
    padding: 100rpx 0;
  }

  .empty-icon {
    font-size: 120rpx;
    display: block;
    margin-bottom: 20rpx;
  }

  .empty-text {
    font-size: 28rpx;
    color: #999;
    display: block;
    margin-bottom: 40rpx;
  }

  .create-btn {
    width: 300rpx;
    height: 80rpx;
    line-height: 80rpx;
    background: #1989fa;
    color: #fff;
    border-radius: 40rpx;
    font-size: 28rpx;
    border: none;
  }

  /* 计划列表样式 */
  .plan-list {
    display: flex;
    flex-direction: column;
    gap: 24rpx;
  }

  .plan-group {
    background: #fff;
    border-radius: 16rpx;
    overflow: hidden;
    box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.05);
  }

  /* 计划头部样式 */
  .plan-header {
    padding: 30rpx;
    display: flex;
    align-items: center;
    justify-content: space-between;
    cursor: pointer;
    background: #fff;
    transition: background 0.2s ease;
    border-bottom: 2rpx solid #f5f5f5;
  }

  .plan-header:active {
    background: #fafafa;
  }

  .plan-info {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 8rpx;
  }

  .plan-title-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16rpx;
  }

  .plan-agent {
    font-size: 32rpx;
    font-weight: bold;
    color: #333;
  }

  .plan-stats {
    font-size: 24rpx;
    color: #1989fa;
    background: #e8f4ff;
    padding: 4rpx 12rpx;
    border-radius: 12rpx;
    font-weight: 500;
  }

  .plan-desc {
    font-size: 26rpx;
    color: #666;
    line-height: 1.4;
  }

  .expand-icon {
    width: 40rpx;
    height: 40rpx;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #999;
    font-size: 36rpx;
    transition: transform 0.3s ease;
    transform: rotate(0deg);
  }

  .expand-icon.expanded {
    transform: rotate(90deg);
  }

  /* 任务列表样式 */
  .task-list {
    display: flex;
    flex-direction: column;
  }

  .task-item {
    padding: 24rpx 30rpx;
    display: flex;
    align-items: flex-start;
    gap: 24rpx;
    background: #fff;
    transition: all 0.3s ease;
    border-bottom: 1rpx solid #f5f5f5;
  }

  .task-item:last-child {
    border-bottom: none;
  }

  .task-item.completed {
    opacity: 0.6;
  }

  .task-item.completed .task-title {
    text-decoration: line-through;
    color: #999;
  }

  .task-checkbox {
    flex-shrink: 0;
    width: 44rpx;
    height: 44rpx;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
  }

  .checkbox-unchecked {
    width: 40rpx;
    height: 40rpx;
    border: 4rpx solid #ddd;
    border-radius: 50%;
    transition: all 0.2s ease;
  }

  .task-item:active .checkbox-unchecked {
    border-color: #4caf50;
    transform: scale(0.9);
  }

  .checkbox-checked {
    width: 44rpx;
    height: 44rpx;
    background: #4caf50;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #fff;
    font-size: 28rpx;
    font-weight: bold;
    animation: checkAnim 0.3s ease;
  }

  @keyframes checkAnim {
    0% {
      transform: scale(0);
    }
    50% {
      transform: scale(1.2);
    }
    100% {
      transform: scale(1);
    }
  }

  .task-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 8rpx;
    cursor: pointer;
  }

  .task-title-row {
    display: flex;
    align-items: center;
    gap: 12rpx;
    flex-wrap: wrap;
  }

  .task-type-tag {
    font-size: 22rpx;
    color: #667eea;
    background: linear-gradient(135deg, #e0e7ff 0%, #f0e6ff 100%);
    padding: 4rpx 14rpx;
    border-radius: 8rpx;
    font-weight: 500;
    flex-shrink: 0;
  }

  .task-title {
    font-size: 30rpx;
    color: #333;
    font-weight: 500;
    line-height: 1.4;
  }

  .task-desc-wrapper {
    position: relative;
  }

  .task-desc {
    font-size: 26rpx;
    color: #666;
    line-height: 1.5;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    overflow: hidden;
    text-overflow: ellipsis;
    transition: all 0.3s ease;
  }

  .task-desc.expanded {
    -webkit-line-clamp: unset;
    line-clamp: unset;
    display: block;
  }

  .expand-hint {
    display: inline-block;
    font-size: 24rpx;
    color: #1989fa;
    margin-top: 8rpx;
    padding: 4rpx 12rpx;
    background: #e8f4ff;
    border-radius: 8rpx;
    font-weight: 500;
  }

  /* 执行时间样式 */
  .task-execute-time {
    font-size: 22rpx;
    color: #ff9800;
    background: #fff8e1;
    padding: 4rpx 12rpx;
    border-radius: 8rpx;
    font-weight: 500;
    flex-shrink: 0;
    margin-left: auto;
  }

  /* 任务步骤样式 */
  .task-steps {
    margin-top: 16rpx;
    padding: 16rpx;
    background: #f8f9fa;
    border-radius: 12rpx;
  }

  .step-item {
    display: flex;
    align-items: flex-start;
    gap: 12rpx;
    margin-bottom: 12rpx;
  }

  .step-item:last-child {
    margin-bottom: 0;
  }

  .step-number {
    width: 36rpx;
    height: 36rpx;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: #fff;
    font-size: 20rpx;
    font-weight: bold;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .step-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 4rpx;
  }

  .step-name {
    font-size: 24rpx;
    color: #333;
    font-weight: 500;
  }

  .step-desc {
    font-size: 22rpx;
    color: #888;
    line-height: 1.4;
  }
</style>
