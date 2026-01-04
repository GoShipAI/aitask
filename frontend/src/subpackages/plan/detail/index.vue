<template>
  <view class="container">
    <view v-if="loading" class="loading">
      <text>加载中...</text>
    </view>

    <view v-else-if="plan" class="content">
      <!-- Plan Card (reusing profile page style) -->
      <view class="plan-card">
        <view class="card-header">
          <text class="plan-name">{{ plan.agent?.name || '未知计划' }}</text>
          <view class="plan-status" :class="`status-${plan.status}`">
            {{ getStatusText(plan.status) }}
          </view>
        </view>

        <text class="plan-desc">{{ plan.description }}</text>

        <view class="plan-date">
          <text class="date-label">📅</text>
          <text class="date-text">{{ formatDateRange() }}</text>
        </view>

        <view class="completion-section">
          <view class="completion-header">
            <text class="completion-label">完成度</text>
            <text class="completion-rate">{{ getCompletionRate() }}</text>
          </view>
          <view class="progress-bar">
            <view class="progress-fill" :style="{ width: getCompletionPercent() + '%' }"></view>
          </view>
        </view>
      </view>

      <!-- New Report Component -->
      <PlanReportCard v-if="report" :report="report" />

      <!-- Tasks Grouped by Date -->
      <view class="section">
        <view class="section-header">
          <text class="section-title">任务列表</text>
          <text class="section-count">{{ plan.tasks?.length || 0 }} 个任务</text>
        </view>

        <view v-if="groupedTasks.length > 0" class="task-groups">
          <view v-for="group in groupedTasks" :key="group.dateKey" class="task-group">
            <view class="date-header">
              <text class="date-label">{{ group.dateLabel }}</text>
            </view>

            <view class="task-list">
              <view v-for="task in group.tasks" :key="task.id" class="task-item">
                <view class="task-status" :class="`status-${task.status}`"></view>
                <view class="task-content">
                  <view class="task-title-row">
                    <text v-if="task.type" class="task-type-tag">{{ task.type }}</text>
                    <text class="task-title">{{ task.title }}</text>
                  </view>
                  <text class="task-desc">{{ task.description }}</text>
                  <!-- Steps 展示 -->
                  <view v-if="task.steps && task.steps.length > 0" class="task-steps">
                    <view v-for="(step, index) in task.steps" :key="index" class="step-item">
                      <view class="step-number">{{ index + 1 }}</view>
                      <view class="step-content">
                        <text class="step-name">{{ step.name }}</text>
                        <text class="step-desc">{{ step.description }}</text>
                      </view>
                    </view>
                  </view>
                </view>
                <view class="task-action">
                  <button
                    v-if="task.status === 'pending' && isToday(task.scheduledAt)"
                    size="mini"
                    type="primary"
                    @click="updateStatus(task.id, 'completed')"
                  >
                    完成
                  </button>
                  <text v-else-if="task.status === 'completed'" class="completed-text">✓</text>
                  <text v-else-if="task.status === 'pending'" class="pending-text">待完成</text>
                </view>
              </view>
            </view>
          </view>
        </view>
        <view v-else class="empty">
          <text class="empty-text">暂无任务</text>
        </view>
      </view>

      <view v-if="plan.status === 'active'" class="actions">
        <button class="complete-btn" type="primary" @click="completePlan" :loading="completing">
          完成计划并生成报告
        </button>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
  import { ref, onMounted, computed } from 'vue'
  import { getPlan, completePlan as completePlanApi } from '@/api/plan'
import { updateTaskStatus } from '@/api/task'
import type { Plan, PlanReport, Task } from '@/types'
import PlanReportCard from '@/components/PlanReportCard.vue'

  const planId = ref(0)
  const plan = ref<Plan | null>(null)
  const report = ref<PlanReport | null>(null)
  const loading = ref(false)
  const completing = ref(false)

  // Group tasks by scheduled date
  const groupedTasks = computed(() => {
    if (!plan.value?.tasks) return []

    const groups = new Map<string, Task[]>()

    plan.value.tasks.forEach(task => {
      const dateKey = formatDateKey(task.scheduledAt)
      if (!groups.has(dateKey)) {
        groups.set(dateKey, [])
      }
      groups.get(dateKey)!.push(task)
    })

    // Convert to array and sort by date
    return Array.from(groups.entries())
      .map(([dateKey, tasks]) => ({
        dateKey,
        dateLabel: formatDateLabel(dateKey),
        tasks: tasks.sort(
          (a, b) => new Date(a.scheduledAt).getTime() - new Date(b.scheduledAt).getTime()
        ),
      }))
      .sort((a, b) => a.dateKey.localeCompare(b.dateKey))
  })

  // Calculate completion rate
  function getCompletionRate() {
    if (!plan.value?.tasks || plan.value.tasks.length === 0) {
      return '0/0'
    }

    const completedCount = plan.value.tasks.filter(t => t.status === 'completed').length
    const totalCount = plan.value.tasks.length

    return `${completedCount}/${totalCount}`
  }

  // Calculate completion percentage
  function getCompletionPercent() {
    if (!plan.value?.tasks || plan.value.tasks.length === 0) {
      return 0
    }

    const completedCount = plan.value.tasks.filter(t => t.status === 'completed').length
    const totalCount = plan.value.tasks.length

    return Math.round((completedCount / totalCount) * 100)
  }

  // Format date range for plan
  function formatDateRange() {
    if (!plan.value) return ''

    const startDate = new Date(plan.value.createdAt)
    const startStr = `${startDate.getFullYear()}-${String(startDate.getMonth() + 1).padStart(
      2,
      '0'
    )}-${String(startDate.getDate()).padStart(2, '0')}`

    if (plan.value.completedAt) {
      const endDate = new Date(plan.value.completedAt)
      const endStr = `${endDate.getFullYear()}-${String(endDate.getMonth() + 1).padStart(
        2,
        '0'
      )}-${String(endDate.getDate()).padStart(2, '0')}`
      return `${startStr} - ${endStr}`
    }

    return `${startStr} - 进行中`
  }

  // Format date key (YYYY-MM-DD)
  function formatDateKey(dateStr: string) {
    const date = new Date(dateStr)
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(
      date.getDate()
    ).padStart(2, '0')}`
  }

  // Format date label with relative terms
  function formatDateLabel(dateKey: string) {
    const date = new Date(dateKey)
    const today = new Date()
    const yesterday = new Date(today)
    yesterday.setDate(yesterday.getDate() - 1)
    const tomorrow = new Date(today)
    tomorrow.setDate(tomorrow.getDate() + 1)

    const todayKey = formatDateKey(today.toISOString())
    const yesterdayKey = formatDateKey(yesterday.toISOString())
    const tomorrowKey = formatDateKey(tomorrow.toISOString())

    const month = date.getMonth() + 1
    const day = date.getDate()

    if (dateKey === todayKey) {
      return `${month}月${day}日 今天`
    } else if (dateKey === yesterdayKey) {
      return `${month}月${day}日 昨天`
    } else if (dateKey === tomorrowKey) {
      return `${month}月${day}日 明天`
    } else {
      return `${month}月${day}日`
    }
  }

  // Check if a date is today
  function isToday(dateStr: string) {
    const taskDate = new Date(dateStr)
    const today = new Date()

    return (
      taskDate.getFullYear() === today.getFullYear() &&
      taskDate.getMonth() === today.getMonth() &&
      taskDate.getDate() === today.getDate()
    )
  }

  async function loadPlan() {
    loading.value = true
    try {
      plan.value = await getPlan(planId.value)
      // 只有当 planReport.id > 0 时才是有效数据
      if (plan.value?.planReport && plan.value.planReport.id > 0) {
        report.value = plan.value.planReport
      }
    } catch (error) {
      console.error('Failed to load plan:', error)
      uni.showToast({
        title: '加载失败',
        icon: 'none',
      })
    } finally {
      loading.value = false
    }
  }

  async function updateStatus(taskId: number, status: string) {
    // Find the task to check if it's scheduled for today
    const task = plan.value?.tasks?.find(t => t.id === taskId)

    if (task && !isToday(task.scheduledAt)) {
      uni.showToast({
        title: '只能完成今天的任务',
        icon: 'none',
      })
      return
    }

    try {
      await updateTaskStatus(taskId, status)
      uni.showToast({
        title: '更新成功',
        icon: 'success',
      })
      loadPlan()
    } catch (error) {
      console.error('Failed to update task:', error)
    }
  }

  async function completePlan() {
    uni.showModal({
      title: '确认完成',
      content: '确定要完成这个计划吗？AI 将为你生成计划报告。',
      success: async res => {
        if (res.confirm) {
          completing.value = true
          try {
            report.value = await completePlanApi(planId.value)
            uni.showToast({
              title: '报告生成成功',
              icon: 'success',
            })
            loadPlan()
          } catch (error) {
            console.error('Failed to complete plan:', error)
            uni.showToast({
              title: '操作失败',
              icon: 'none',
            })
          } finally {
            completing.value = false
          }
        }
      },
    })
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

  function formatDateTime(dateStr: string) {
    const date = new Date(dateStr)
    return `${date.getMonth() + 1}月${date.getDate()}日 ${date.getHours()}:${String(
      date.getMinutes()
    ).padStart(2, '0')}`
  }

  onMounted(() => {
    const pages = getCurrentPages()
    const currentPage = pages[pages.length - 1] as any
    planId.value = Number(currentPage.options.id)

    if (planId.value) {
      loadPlan()
    }
  })
</script>

<style scoped>
  .container {
    min-height: 100vh;
    background-color: #f5f5f5;
  }

  .loading {
    padding: 100rpx;
    text-align: center;
    color: #999;
  }

  .content {
    padding: 30rpx;
  }

  /* Plan Card (from profile page) */
  .plan-card {
    background: #fff;
    border-radius: 20rpx;
    padding: 30rpx;
    margin-bottom: 30rpx;
    box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.08);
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
    font-size: 28rpx;
    color: #666;
    line-height: 1.6;
    display: block;
    margin-bottom: 20rpx;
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

  /* Task Section */
  .section {
    background: #fff;
    border-radius: 16rpx;
    padding: 30rpx;
    margin-bottom: 20rpx;
  }

  .section-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20rpx;
  }

  .section-title {
    font-size: 32rpx;
    color: #333;
    font-weight: bold;
  }

  .section-count {
    font-size: 24rpx;
    color: #999;
  }

  /* Task Groups */
  .task-groups {
    display: flex;
    flex-direction: column;
    gap: 30rpx;
  }

  .task-group {
    display: flex;
    flex-direction: column;
  }

  .date-header {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    padding: 12rpx 20rpx;
    border-radius: 8rpx;
    margin-bottom: 16rpx;
  }

  .date-header .date-label {
    font-size: 26rpx;
    color: #fff;
    font-weight: bold;
  }

  .task-list {
    display: flex;
    flex-direction: column;
  }

  .task-item {
    display: flex;
    align-items: flex-start;
    padding: 20rpx 0;
    border-bottom: 1rpx solid #f0f0f0;
  }

  .task-item:last-child {
    border-bottom: none;
  }

  .task-status {
    width: 8rpx;
    height: 50rpx;
    border-radius: 4rpx;
    margin-right: 20rpx;
    flex-shrink: 0;
  }

  .status-pending {
    background-color: #ff9800;
  }

  .status-in_progress {
    background-color: #2196f3;
  }

  .task-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 8rpx;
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
    font-size: 28rpx;
    color: #333;
    font-weight: bold;
  }

  .task-desc {
    font-size: 26rpx;
    color: #666;
    line-height: 1.5;
  }

  /* Task Steps */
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

  .task-time {
    font-size: 24rpx;
    color: #999;
  }

  .task-action {
    margin-left: 20rpx;
    flex-shrink: 0;
    display: flex;
    align-items: center;
  }

  .completed-text {
    color: #4caf50;
    font-size: 32rpx;
    font-weight: bold;
  }

  .pending-text {
    color: #ff9800;
    font-size: 24rpx;
  }

  .empty {
    padding: 60rpx 0;
    text-align: center;
  }

  .empty-text {
    font-size: 26rpx;
    color: #999;
  }

  .actions {
    padding: 0 30rpx 30rpx;
  }

  .complete-btn {
    width: 100%;
    height: 90rpx;
    line-height: 90rpx;
    border-radius: 45rpx;
    font-size: 32rpx;
    font-weight: bold;
  }

  .report-section {
    background: #fff;
    border-radius: 16rpx;
    padding: 30rpx;
    margin-bottom: 20rpx;
  }

  .report-content {
    background: #f5f5f5;
    border-radius: 12rpx;
    padding: 30rpx;
  }

  .report-text {
    font-size: 28rpx;
    color: #333;
    line-height: 1.8;
    white-space: pre-wrap;
  }

  .report-meta {
    margin-top: 20rpx;
    padding-top: 20rpx;
    border-top: 1rpx solid #e0e0e0;
  }

  .meta-text {
    font-size: 24rpx;
    color: #999;
  }
</style>
