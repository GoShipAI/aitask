<template>
  <view class="container">
    <view class="date-picker">
      <picker mode="date" :value="selectedDate" @change="onDateChange">
        <view class="date-text">
          {{ formattedDate }}
        </view>
      </picker>
    </view>

    <view v-if="loading" class="loading">
      <text>加载中...</text>
    </view>

    <view v-else-if="tasks.length === 0" class="empty">
      <text class="empty-icon">📝</text>
      <text class="empty-text">暂无任务</text>
    </view>

    <view v-else class="task-list">
      <view
        v-for="task in tasks"
        :key="task.id"
        class="task-item"
        @click="goToTaskDetail(task.id)"
      >
        <view class="task-status" :class="`status-${task.status}`"></view>
        <view class="task-content">
          <text class="task-title">{{ task.title }}</text>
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
            v-if="task.status === 'pending'"
            size="mini"
            type="primary"
            @click.stop="updateStatus(task.id, 'completed')"
          >
            完成
          </button>
          <text v-else-if="task.status === 'completed'" class="completed-text">
            ✓ 已完成
          </text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { getTaskList, updateTaskStatus } from '@/api/task'
import type { Task } from '@/types'

const selectedDate = ref('')
const tasks = ref<Task[]>([])
const loading = ref(false)

const formattedDate = computed(() => {
  if (!selectedDate.value) return '选择日期'
  const date = new Date(selectedDate.value)
  return `${date.getMonth() + 1}月${date.getDate()}日`
})

async function loadTasks() {
  loading.value = true
  try {
    tasks.value = await getTaskList(selectedDate.value)
  } catch (error) {
    console.error('Failed to load tasks:', error)
  } finally {
    loading.value = false
  }
}

function onDateChange(e: any) {
  selectedDate.value = e.detail.value
  loadTasks()
}

async function updateStatus(taskId: number, status: string) {
  try {
    await updateTaskStatus(taskId, status)
    uni.showToast({
      title: '更新成功',
      icon: 'success'
    })
    loadTasks()
  } catch (error) {
    console.error('Failed to update task:', error)
  }
}

function goToTaskDetail(taskId: number) {
  // TODO: 跳转到任务详情页
  console.log('Go to task detail:', taskId)
}

onMounted(() => {
  loadTasks()
})
</script>

<style scoped>
.container {
  min-height: 100vh;
  background-color: #f5f5f5;
}

.date-picker {
  background: #fff;
  padding: 30rpx;
  margin-bottom: 20rpx;
}

.date-text {
  font-size: 32rpx;
  color: #333;
  text-align: center;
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

.task-list {
  padding: 0 30rpx;
}

.task-item {
  background: #fff;
  border-radius: 16rpx;
  padding: 30rpx;
  margin-bottom: 20rpx;
  display: flex;
  align-items: center;
}

.task-status {
  width: 12rpx;
  height: 60rpx;
  border-radius: 6rpx;
  margin-right: 20rpx;
}

.status-pending {
  background-color: #ff9800;
}

.status-in_progress {
  background-color: #2196f3;
}

.status-completed {
  background-color: #4caf50;
}

.status-cancelled {
  background-color: #9e9e9e;
}

.task-content {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.task-title {
  font-size: 30rpx;
  color: #333;
  font-weight: bold;
  margin-bottom: 10rpx;
}

.task-desc {
  font-size: 26rpx;
  color: #666;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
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

.task-action {
  margin-left: 20rpx;
}

.completed-text {
  color: #4caf50;
  font-size: 26rpx;
}
</style>
