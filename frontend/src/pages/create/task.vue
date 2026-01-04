<template>
  <view class="container">
    <!-- 智能体信息头部 -->
    <view class="agent-header">
      <view class="agent-avatar-container">
        <view class="agent-avatar">
          <text class="avatar-text">{{ agent?.name.substring(0, 2) }}</text>
        </view>
        <view class="avatar-glow"></view>
      </view>

      <view class="agent-info">
        <text class="agent-name">{{ agent?.name }}</text>
        <view class="model-badge">
          <text class="model-name">{{ agent?.modelName }}</text>
        </view>
      </view>
    </view>

    <!-- 对话区域 -->
    <scroll-view class="chat-container" :scroll-y="true" :scroll-into-view="scrollIntoView">
      <!-- 消息列表 -->
      <view
        v-for="(message, index) in messages"
        :key="index"
        :id="`msg-${index}`"
        class="message-bubble"
        :class="message.type === 'ai' ? 'ai-message' : 'user-message'"
      >
        <view class="bubble-content">
          <text class="message-text">{{ message.content }}</text>
        </view>
        <view class="message-time">{{ message.time }}</view>
      </view>

      <!-- 用户输入提示 -->
      <view v-if="messages.length === 1 && !currentInput" class="input-hint">
        <text class="hint-icon">💬</text>
        <text class="hint-text">在下方输入你的需求...</text>
      </view>
    </scroll-view>

    <!-- 底部输入区域 -->
    <view class="input-container">
      <view class="input-wrapper">
        <textarea
          v-model="currentInput"
          class="input-field"
          placeholder="例如：我想养成每天运动的习惯，帮我制定一个月的运动计划"
          placeholder-class="input-placeholder"
          maxlength="500"
          :auto-height="true"
          :show-confirm-bar="false"
          @focus="handleFocus"
          @blur="handleBlur"
        />
        <text class="char-count">{{ currentInput.length }}/500</text>
      </view>

      <!-- 按钮组 -->
      <view class="button-group">
        <button
          v-if="messages.length > 1"
          class="generate-btn"
          :class="{ 'generate-btn-active': hasUserMessages }"
          @click="handleGenerate"
          :disabled="!hasUserMessages"
        >
          <text class="send-icon">🚀</text>
          <text class="send-text">开始生成</text>
        </button>

        <button
          class="send-btn"
          :class="{ 'send-btn-active': canSend }"
          @click="handleSendMessage"
          :disabled="!canSend"
        >
          <text class="send-icon">💬</text>
          <text class="send-text">{{ messages.length === 1 ? '发送需求' : '补充说明' }}</text>
        </button>
      </view>
    </view>

    <!-- 确认弹框 -->
    <view v-if="showConfirmModal" class="modal-overlay" @click="closeConfirmModal">
      <view class="modal-container" @click.stop>
        <!-- 图标 -->
        <view class="confirm-icon-container">
          <view class="confirm-circle">
            <text class="confirm-icon">🤔</text>
          </view>
        </view>

        <!-- 标题和描述 -->
        <view class="modal-content">
          <text class="modal-title">确认生成任务？</text>
          <text class="modal-desc">是否需要继续完善任务描述，还是立即开始生成任务计划？</text>
        </view>

        <!-- 按钮组 -->
        <view class="modal-actions">
          <button class="action-btn secondary-btn" @click="continuePerfect">
            <text class="btn-text">继续完善</text>
          </button>
          <button class="action-btn primary-btn" @click="confirmGenerate" :loading="loading">
            <text class="btn-text">{{ loading ? '生成中...' : '立刻生成' }}</text>
          </button>
        </view>
      </view>
    </view>

    <!-- 成功弹框 -->
    <view v-if="showSuccessModal" class="modal-overlay" @click="closeModal">
      <view class="modal-container" @click.stop>
        <!-- 成功动画图标 -->
        <view class="success-icon-container">
          <view class="success-circle">
            <text class="success-icon">✓</text>
          </view>
          <view class="success-glow"></view>
        </view>

        <!-- 标题和描述 -->
        <view class="modal-content">
          <text class="modal-title">任务创建成功！</text>
          <text class="modal-desc">{{ agent?.name }} 正在为你生成任务计划</text>
          <text class="modal-hint">你可以前往任务列表查看详情</text>
        </view>

        <!-- 按钮组 -->
        <view class="modal-actions">
          <button class="action-btn secondary-btn" @click="closeModal">
            <text class="btn-text">稍后查看</text>
          </button>
          <button class="action-btn primary-btn" @click="goToTaskList">
            <text class="btn-text">立即查看</text>
            <text class="btn-arrow">→</text>
          </button>
        </view>
      </view>
    </view>

    <!-- 限流提示弹框 -->
    <view v-if="showLimitModal" class="modal-overlay" @click="closeLimitModal">
      <view class="modal-container" @click.stop>
        <!-- 限流图标 -->
        <view class="limit-icon-container">
          <view class="limit-circle">
            <text class="limit-icon">⏰</text>
          </view>
        </view>

        <!-- 标题和描述 -->
        <view class="modal-content">
          <text class="modal-title">今日次数已用完</text>
          <text class="modal-desc">每天最多可创建 5 个计划</text>
          <text class="modal-hint">明天再来继续创建吧~</text>
        </view>

        <!-- 按钮 -->
        <view class="modal-actions">
          <button class="action-btn primary-btn" @click="closeLimitModal">
            <text class="btn-text">我知道了</text>
          </button>
        </view>
      </view>
    </view>

    <!-- AI生成中弹窗 -->
    <view v-if="showGeneratingModal" class="modal-overlay generating-overlay">
      <view class="modal-container generating-modal">
        <!-- 生成中动画图标 -->
        <view class="generating-icon-container">
          <view class="generating-circle">
            <view class="generating-spinner"></view>
          </view>
          <view class="generating-glow"></view>
        </view>

        <!-- 标题和描述 -->
        <view class="modal-content">
          <text class="modal-title">AI 正在生成中</text>
          <text class="modal-desc">{{ agent?.name }} 正在为你制定专属计划</text>
          <text class="modal-hint">请耐心等待，这可能需要几秒钟...</text>
        </view>

        <!-- 进度提示 -->
        <view class="generating-tips">
          <view class="tip-item" :class="{ 'tip-active': generatingStep >= 1 }">
            <text class="tip-icon">{{ generatingStep >= 1 ? '✓' : '○' }}</text>
            <text class="tip-text">分析你的需求</text>
          </view>
          <view class="tip-item" :class="{ 'tip-active': generatingStep >= 2 }">
            <text class="tip-icon">{{ generatingStep >= 2 ? '✓' : '○' }}</text>
            <text class="tip-text">制定任务计划</text>
          </view>
          <view class="tip-item" :class="{ 'tip-active': generatingStep >= 3 }">
            <text class="tip-icon">{{ generatingStep >= 3 ? '✓' : '○' }}</text>
            <text class="tip-text">优化执行方案</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 表单弹窗 -->
    <view v-if="showFormModal" class="modal-overlay" @click="closeFormModal">
      <view class="form-modal-container" @click.stop>
        <!-- 标题 -->
        <view class="form-modal-header">
          <text class="form-modal-title">完善信息</text>
          <text class="form-modal-subtitle">请填写以下信息以生成更精准的计划</text>
        </view>

        <!-- 表单内容 -->
        <scroll-view class="form-scroll" scroll-y>
          <view class="form-fields">
            <view
              v-for="field in agent?.formFields"
              :key="field.name"
              class="form-field"
            >
              <view class="field-label">
                <text class="label-text">{{ field.label }}</text>
                <text v-if="field.required" class="required-star">*</text>
                <text v-if="field.unit" class="field-unit">（{{ field.unit }}）</text>
              </view>

              <!-- 输入框 -->
              <input
                v-if="field.type === 'input'"
                v-model="formData[field.name]"
                class="field-input"
                :class="{ 'field-error': formErrors[field.name] }"
                :placeholder="field.placeholder || `请输入${field.label}`"
              />

              <!-- 数字输入 -->
              <input
                v-else-if="field.type === 'number'"
                :value="formData[field.name]"
                type="digit"
                class="field-input"
                :class="{ 'field-error': formErrors[field.name] }"
                :placeholder="field.placeholder || `请输入${field.label}`"
                @input="handleNumberInput(field.name, $event)"
              />

              <!-- 多行文本 -->
              <textarea
                v-else-if="field.type === 'textarea'"
                v-model="formData[field.name]"
                class="field-textarea"
                :class="{ 'field-error': formErrors[field.name] }"
                :placeholder="field.placeholder || `请输入${field.label}`"
                :auto-height="true"
              />

              <!-- 日期选择 -->
              <picker
                v-else-if="field.type === 'date'"
                mode="date"
                :value="formData[field.name]"
                @change="e => handleDateChange(field.name, e)"
              >
                <view
                  class="field-picker"
                  :class="{ 'field-error': formErrors[field.name], 'placeholder': !formData[field.name] }"
                >
                  <text>{{ formData[field.name] || field.placeholder || `请选择${field.label}` }}</text>
                  <text class="picker-arrow">▼</text>
                </view>
              </picker>

              <!-- 选择器 -->
              <picker
                v-else-if="field.type === 'select'"
                mode="selector"
                :range="field.options?.map(o => o.label) || []"
                :value="field.options?.findIndex(o => o.value === formData[field.name]) ?? -1"
                @change="e => handleSelectChange(field, e)"
              >
                <view
                  class="field-picker"
                  :class="{ 'field-error': formErrors[field.name], 'placeholder': !formData[field.name] }"
                >
                  <text>{{ field.options?.find(o => o.value === formData[field.name])?.label || field.placeholder || `请选择${field.label}` }}</text>
                  <text class="picker-arrow">▼</text>
                </view>
              </picker>

              <!-- 错误提示 -->
              <text v-if="formErrors[field.name]" class="error-text">{{ formErrors[field.name] }}</text>
            </view>
          </view>
        </scroll-view>

        <!-- 按钮组 -->
        <view class="form-modal-actions">
          <button class="action-btn secondary-btn" @click="closeFormModal">
            <text class="btn-text">取消</text>
          </button>
          <button class="action-btn primary-btn" @click="submitFormAndGenerate" :loading="loading">
            <text class="btn-text">{{ loading ? '生成中...' : '开始生成' }}</text>
          </button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
  import { ref, computed, nextTick } from 'vue'
  import { onShow } from '@dcloudio/uni-app'
  import { getAgentList } from '@/api/agent'
  import { createPlan } from '@/api/plan'
  import { isLoggedIn, login, setToken } from '@/utils/auth'
  import type { Agent, FormField } from '@/types'

  interface Message {
    type: 'ai' | 'user'
    content: string
    time: string
  }

  const agentId = ref<number>(0)
  const agent = ref<Agent | null>(null)
  const currentInput = ref('')
  const loading = ref(false)
  const isInputFocused = ref(false)
  const showSuccessModal = ref(false)
  const showConfirmModal = ref(false)
  const showFormModal = ref(false)
  const showLimitModal = ref(false)
  const showGeneratingModal = ref(false)
  const generatingStep = ref(0)
  const generatingTimer = ref<ReturnType<typeof setInterval> | null>(null)
  const messages = ref<Message[]>([])
  const scrollIntoView = ref('')

  // 表单数据
  const formData = ref<Record<string, string>>({})
  const formErrors = ref<Record<string, string>>({})

  // 是否有表单字段需要填写
  const hasFormFields = computed(() => {
    return agent.value?.formFields && agent.value.formFields.length > 0
  })

  const canSend = computed(() => {
    return currentInput.value.trim().length > 0
  })

  const hasUserMessages = computed(() => {
    return messages.value.some(m => m.type === 'user')
  })

  function getCurrentTime() {
    const now = new Date()
    const hours = now.getHours().toString().padStart(2, '0')
    const minutes = now.getMinutes().toString().padStart(2, '0')
    return `${hours}:${minutes}`
  }

  async function loadAgent() {
    try {
      const agents = await getAgentList()
      agent.value = agents.find(a => a.id === agentId.value) || null

      if (!agent.value) {
        uni.showToast({
          title: '智能体不存在',
          icon: 'none',
        })
        setTimeout(() => {
          uni.navigateBack()
        }, 1500)
        return
      }

      // 添加初始欢迎消息
      messages.value.push({
        type: 'ai',
        content: `你好！我是 ${agent.value.name}。${agent.value.description}\n\n请告诉我你想要完成什么任务，我会为你制定详细的执行计划。`,
        time: getCurrentTime(),
      })
    } catch (error) {
      console.error('Failed to load agent:', error)
      uni.showToast({
        title: '加载失败',
        icon: 'none',
      })
    }
  }

  function handleFocus() {
    isInputFocused.value = true
  }

  function handleBlur() {
    isInputFocused.value = false
  }

  async function handleSendMessage() {
    if (!canSend.value) return

    const userMessage = currentInput.value.trim()

    // 添加用户消息
    messages.value.push({
      type: 'user',
      content: userMessage,
      time: getCurrentTime(),
    })

    // 清空输入框
    currentInput.value = ''

    // 滚动到底部
    await nextTick()
    scrollIntoView.value = `msg-${messages.value.length - 1}`

    // 模拟 AI 思考延迟
    setTimeout(() => {
      // 添加 AI 回复
      messages.value.push({
        type: 'ai',
        content: '收到！还有其他内容需要补充吗？',
        time: getCurrentTime(),
      })

      // 滚动到底部
      nextTick(() => {
        scrollIntoView.value = `msg-${messages.value.length - 1}`
      })
    }, 800)
  }

  function handleGenerate() {
    if (!hasUserMessages.value) return
    showConfirmModal.value = true
  }

  function closeConfirmModal() {
    showConfirmModal.value = false
  }

  function continuePerfect() {
    showConfirmModal.value = false
    // 用户可以继续输入
  }

  // 初始化表单数据（设置默认值）
  function initFormData() {
    if (!agent.value?.formFields) return

    const data: Record<string, string> = {}
    for (const field of agent.value.formFields) {
      if (field.defaultValue) {
        // 处理特殊默认值
        if (field.defaultValue === 'today' && field.type === 'date') {
          data[field.name] = new Date().toISOString().split('T')[0]
        } else {
          data[field.name] = field.defaultValue || ''
        }
      } else {
        data[field.name] = ''
      }
    }
    formData.value = data
    formErrors.value = {}
  }

  // 验证表单
  function validateForm(): boolean {
    if (!agent.value?.formFields) return true

    const errors: Record<string, string> = {}
    let isValid = true

    for (const field of agent.value.formFields) {
      const value = formData.value[field.name]?.trim() || ''

      if (field.required && !value) {
        errors[field.name] = `请填写${field.label}`
        isValid = false
        continue
      }

      if (field.type === 'number' && value) {
        const num = parseFloat(value)
        if (isNaN(num)) {
          errors[field.name] = `${field.label}必须是数字`
          isValid = false
        } else {
          if (field.min !== undefined && num < field.min) {
            errors[field.name] = `${field.label}不能小于${field.min}`
            isValid = false
          }
          if (field.max !== undefined && num > field.max) {
            errors[field.name] = `${field.label}不能大于${field.max}`
            isValid = false
          }
        }
      }
    }

    formErrors.value = errors
    return isValid
  }

  // 点击确认生成后的处理
  async function confirmGenerate() {
    if (!agent.value) return

    // 如果有表单字段，显示表单弹窗
    if (hasFormFields.value) {
      showConfirmModal.value = false
      initFormData()
      showFormModal.value = true
      return
    }

    // 没有表单字段，直接生成
    await doCreatePlan()
  }

  // 关闭表单弹窗
  function closeFormModal() {
    showFormModal.value = false
  }

  // 处理数字输入（过滤非数字字符）
  function handleNumberInput(fieldName: string, e: Event | { detail: { value: string } }) {
    // 获取输入值（兼容不同平台）
    const rawValue = 'detail' in e ? e.detail.value : (e.target as HTMLInputElement)?.value || ''
    // 只允许数字和小数点
    const value = rawValue.replace(/[^\d.]/g, '')
    // 确保只有一个小数点
    const parts = value.split('.')
    if (parts.length > 2) {
      formData.value[fieldName] = parts[0] + '.' + parts.slice(1).join('')
    } else {
      formData.value[fieldName] = value
    }
  }

  // 处理日期选择变化
  function handleDateChange(fieldName: string, e: { detail: { value: string } }) {
    formData.value[fieldName] = e.detail.value
  }

  // 处理选择器变化
  function handleSelectChange(field: FormField, e: { detail: { value: number } }) {
    const selectedIndex = e.detail.value
    formData.value[field.name] = field.options?.[selectedIndex]?.value || ''
  }

  // 提交表单并生成计划
  async function submitFormAndGenerate() {
    if (!validateForm()) {
      uni.showToast({
        title: '请完善表单信息',
        icon: 'none',
      })
      return
    }

    showFormModal.value = false
    await doCreatePlan()
  }

  // 开始生成进度动画
  function startGeneratingAnimation() {
    generatingStep.value = 0
    showGeneratingModal.value = true

    // 模拟进度步骤
    let step = 0
    generatingTimer.value = setInterval(() => {
      step++
      if (step <= 3) {
        generatingStep.value = step
      }
    }, 800)
  }

  // 停止生成进度动画
  function stopGeneratingAnimation() {
    if (generatingTimer.value) {
      clearInterval(generatingTimer.value)
      generatingTimer.value = null
    }
    showGeneratingModal.value = false
    generatingStep.value = 0
  }

  // 执行创建计划
  async function doCreatePlan() {
    if (!agent.value) return

    loading.value = true

    // 显示生成中弹窗
    startGeneratingAnimation()

    try {
      // 收集所有用户消息作为字符串数组
      const chatRecords = messages.value
        .filter(m => m.type === 'user')
        .map(m => m.content)

      // 将聊天记录合并为描述，满足后端要求
      const description = chatRecords.join('\n\n')

      const result = await createPlan({
        agentId: agent.value.id,
        description,
        chatRecords,
        formData: hasFormFields.value ? formData.value : undefined,
      })

      console.log('✅ Plan created successfully:', result)

      // 确保所有步骤都完成
      generatingStep.value = 3

      // 延迟一下再关闭，让用户看到完成状态
      setTimeout(() => {
        stopGeneratingAnimation()
        loading.value = false
        showConfirmModal.value = false
        showSuccessModal.value = true
      }, 500)
    } catch (error: any) {
      console.error('❌ Failed to create plan:', error)
      stopGeneratingAnimation()
      loading.value = false
      showConfirmModal.value = false

      // 检查是否是限流错误
      if (error.message?.includes('今日创建次数已达上限') || error.message?.includes('daily_limit')) {
        showLimitModal.value = true
      }
      // 其他错误已经在 request.ts 中显示了 toast
    }
  }

  function closeLimitModal() {
    showLimitModal.value = false
    uni.navigateBack()
  }

  function closeModal() {
    showSuccessModal.value = false
    uni.navigateBack()
  }

  function goToTaskList() {
    showSuccessModal.value = false
    uni.switchTab({
      url: '/pages/index/index',
    })
  }

  onShow(async () => {
    // 获取页面参数
    const pages = getCurrentPages()
    const currentPage = pages[pages.length - 1] as any
    agentId.value = Number(currentPage.options.agentId)

    // H5 端需要先检查登录状态
    // #ifdef H5
    if (!isLoggedIn()) {
      try {
        const result = await login()
        if (result && result.token) {
          setToken(result.token)
        }
      } catch (error) {
        console.error('登录失败:', error)
        return
      }
    }
    // #endif

    loadAgent()
  })
</script>

<style scoped>
  .container {
    height: 100vh;
    background: linear-gradient(180deg, #f8fafc 0%, #f1f5f9 100%);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  /* 智能体信息头部 */
  .agent-header {
    flex-shrink: 0;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    padding: 40rpx 30rpx 30rpx;
    display: flex;
    align-items: center;
    box-shadow: 0 8rpx 24rpx rgba(102, 126, 234, 0.3);
    z-index: 99;
    overflow: hidden;
  }

  .agent-header::before {
    content: '';
    position: absolute;
    top: -50%;
    right: -20%;
    width: 300rpx;
    height: 300rpx;
    background: radial-gradient(circle, rgba(255, 255, 255, 0.2) 0%, transparent 70%);
    border-radius: 50%;
  }

  .agent-avatar-container {
    position: relative;
    margin-right: 24rpx;
    flex-shrink: 0;
  }

  .agent-avatar {
    width: 96rpx;
    height: 96rpx;
    border-radius: 20rpx;
    background: rgba(255, 255, 255, 0.2);
    border: 3rpx solid rgba(255, 255, 255, 0.4);
    display: flex;
    align-items: center;
    justify-content: center;
    position: relative;
    z-index: 2;
    backdrop-filter: blur(10rpx);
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
    background: rgba(255, 255, 255, 0.4);
    filter: blur(20rpx);
    z-index: 1;
  }

  .agent-info {
    flex: 1;
    min-width: 0;
  }

  .agent-name {
    font-size: 36rpx;
    font-weight: bold;
    color: #fff;
    display: block;
    margin-bottom: 12rpx;
  }

  .model-badge {
    display: inline-block;
    padding: 8rpx 20rpx;
    border-radius: 20rpx;
    background: rgba(255, 255, 255, 0.2);
    backdrop-filter: blur(10rpx);
  }

  .model-name {
    font-size: 24rpx;
    color: #fff;
  }

  /* 对话区域 */
  .chat-container {
    flex: 1;
    min-height: 0;
    padding: 30rpx;
    padding-bottom: 20rpx;
  }

  .message-bubble {
    margin-bottom: 30rpx;
    animation: fadeInUp 0.4s ease;
  }

  @keyframes fadeInUp {
    from {
      opacity: 0;
      transform: translateY(20rpx);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }

  /* AI 消息 */
  .ai-message {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
  }

  .ai-message .bubble-content {
    background: #fff;
    border-radius: 24rpx 24rpx 24rpx 8rpx;
    padding: 24rpx 28rpx;
    max-width: 80%;
    box-shadow: 0 4rpx 12rpx rgba(0, 0, 0, 0.08);
    border: 2rpx solid rgba(102, 126, 234, 0.1);
  }

  .message-text {
    font-size: 28rpx;
    color: #333;
    line-height: 1.6;
    display: block;
  }

  .prompt-text {
    margin-top: 16rpx;
    color: #666;
    font-size: 26rpx;
  }

  .message-time {
    font-size: 22rpx;
    color: #999;
    margin-top: 8rpx;
    margin-left: 12rpx;
  }

  /* 用户消息 */
  .user-message {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    padding-right: 60rpx;
  }

  .user-message .bubble-content {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    border-radius: 24rpx 24rpx 8rpx 24rpx;
    padding: 24rpx 28rpx;
    max-width: 75%;
    box-shadow: 0 4rpx 12rpx rgba(102, 126, 234, 0.3);
  }

  .user-message .message-text {
    color: #fff;
  }

  /* 输入提示 */
  .input-hint {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 80rpx 0;
    opacity: 0.5;
  }

  .hint-icon {
    font-size: 80rpx;
    margin-bottom: 20rpx;
  }

  .hint-text {
    font-size: 26rpx;
    color: #999;
  }

  /* 底部输入区域 */
  .input-container {
    flex-shrink: 0;
    background: #fff;
    padding: 20rpx 30rpx;
    padding-bottom: calc(20rpx + env(safe-area-inset-bottom));
    border-top: 1rpx solid #e5e7eb;
    box-shadow: 0 -4rpx 12rpx rgba(0, 0, 0, 0.05);
    z-index: 100;
  }

  .input-wrapper {
    background: #f9fafb;
    border-radius: 20rpx;
    padding: 20rpx 24rpx;
    margin-bottom: 20rpx;
    border: 2rpx solid #e5e7eb;
    transition: all 0.3s ease;
  }

  .input-wrapper:focus-within {
    border-color: #667eea;
    background: #fff;
  }

  .input-field {
    width: 100%;
    min-height: 80rpx;
    max-height: 200rpx;
    font-size: 28rpx;
    line-height: 1.6;
    color: #333;
    box-sizing: border-box;
  }

  .input-placeholder {
    color: #9ca3af;
  }

  .char-count {
    font-size: 22rpx;
    color: #9ca3af;
    text-align: right;
    display: block;
    margin-top: 8rpx;
  }

  /* 按钮组 */
  .button-group {
    display: flex;
    gap: 16rpx;
    width: 100%;
  }

  .send-btn {
    flex: 2;
    height: 88rpx;
    border-radius: 44rpx;
    background: #e5e7eb;
    display: flex;
    align-items: center;
    justify-content: center;
    border: none;
    transition: all 0.3s ease;
  }

  .send-btn-active {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    box-shadow: 0 8rpx 24rpx rgba(102, 126, 234, 0.4);
    transform: translateY(-2rpx);
  }

  .send-btn-active:active {
    transform: translateY(0);
  }

  .send-icon {
    font-size: 36rpx;
    margin-right: 12rpx;
  }

  .send-text {
    font-size: 30rpx;
    font-weight: bold;
    color: #9ca3af;
  }

  .send-btn-active .send-text {
    color: #fff;
  }

  /* 生成按钮 */
  .generate-btn {
    flex: 1;
    height: 88rpx;
    border-radius: 44rpx;
    background: #e5e7eb;
    display: flex;
    align-items: center;
    justify-content: center;
    border: none;
    transition: all 0.3s ease;
  }

  .generate-btn-active {
    background: linear-gradient(135deg, #10b981 0%, #059669 100%);
    box-shadow: 0 8rpx 24rpx rgba(16, 185, 129, 0.4);
    transform: translateY(-2rpx);
  }

  .generate-btn-active:active {
    transform: translateY(0);
  }

  .generate-btn .send-text {
    font-size: 30rpx;
    font-weight: bold;
    color: #9ca3af;
  }

  .generate-btn-active .send-text {
    color: #fff;
  }

  /* 确认弹框 */
  .confirm-icon-container {
    display: flex;
    justify-content: center;
    margin-bottom: 40rpx;
  }

  .confirm-circle {
    width: 120rpx;
    height: 120rpx;
    border-radius: 50%;
    background: linear-gradient(135deg, #f59e0b 0%, #d97706 100%);
    display: flex;
    align-items: center;
    justify-content: center;
    animation: successPulse 0.6s ease;
  }

  .confirm-icon {
    font-size: 72rpx;
  }

  /* 限流弹框图标 */
  .limit-icon-container {
    display: flex;
    justify-content: center;
    margin-bottom: 40rpx;
  }

  .limit-circle {
    width: 120rpx;
    height: 120rpx;
    border-radius: 50%;
    background: linear-gradient(135deg, #f59e0b 0%, #ea580c 100%);
    display: flex;
    align-items: center;
    justify-content: center;
    animation: successPulse 0.6s ease;
  }

  .limit-icon {
    font-size: 72rpx;
  }

  /* 成功弹框 */
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    background: rgba(0, 0, 0, 0.6);
    backdrop-filter: blur(8rpx);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 99999;
    animation: fadeIn 0.3s ease;
  }

  @keyframes fadeIn {
    from {
      opacity: 0;
    }
    to {
      opacity: 1;
    }
  }

  .modal-container {
    width: 600rpx;
    background: #fff;
    border-radius: 32rpx;
    padding: 60rpx 40rpx 40rpx;
    box-shadow: 0 20rpx 60rpx rgba(0, 0, 0, 0.3);
    animation: modalSlideUp 0.4s ease;
    position: relative;
  }

  @keyframes modalSlideUp {
    from {
      opacity: 0;
      transform: translateY(100rpx) scale(0.9);
    }
    to {
      opacity: 1;
      transform: translateY(0) scale(1);
    }
  }

  /* 成功图标 */
  .success-icon-container {
    display: flex;
    justify-content: center;
    margin-bottom: 40rpx;
    position: relative;
  }

  .success-circle {
    width: 120rpx;
    height: 120rpx;
    border-radius: 50%;
    background: linear-gradient(135deg, #10b981 0%, #059669 100%);
    display: flex;
    align-items: center;
    justify-content: center;
    position: relative;
    z-index: 2;
    animation: successPulse 0.6s ease;
  }

  @keyframes successPulse {
    0% {
      transform: scale(0);
      opacity: 0;
    }
    50% {
      transform: scale(1.1);
    }
    100% {
      transform: scale(1);
      opacity: 1;
    }
  }

  .success-icon {
    font-size: 72rpx;
    font-weight: bold;
    color: #fff;
  }

  .success-glow {
    position: absolute;
    width: 120rpx;
    height: 120rpx;
    border-radius: 50%;
    background: linear-gradient(135deg, #10b981 0%, #059669 100%);
    filter: blur(30rpx);
    opacity: 0.6;
    z-index: 1;
    animation: glowPulse 2s ease-in-out infinite;
  }

  @keyframes glowPulse {
    0%,
    100% {
      transform: scale(1);
      opacity: 0.6;
    }
    50% {
      transform: scale(1.2);
      opacity: 0.8;
    }
  }

  /* 弹框内容 */
  .modal-content {
    text-align: center;
    margin-bottom: 40rpx;
  }

  .modal-title {
    font-size: 40rpx;
    font-weight: bold;
    color: #1f2937;
    display: block;
    margin-bottom: 16rpx;
  }

  .modal-desc {
    font-size: 28rpx;
    color: #6b7280;
    display: block;
    line-height: 1.6;
    margin-bottom: 12rpx;
  }

  .modal-hint {
    font-size: 24rpx;
    color: #9ca3af;
    display: block;
    line-height: 1.5;
  }

  /* 按钮组 */
  .modal-actions {
    display: flex;
    gap: 20rpx;
  }

  .action-btn {
    flex: 1;
    height: 88rpx;
    border-radius: 44rpx;
    display: flex;
    align-items: center;
    justify-content: center;
    border: none;
    transition: all 0.3s ease;
    position: relative;
  }

  .secondary-btn {
    background: #f3f4f6;
    border: 2rpx solid #e5e7eb;
  }

  .secondary-btn:active {
    background: #e5e7eb;
    transform: scale(0.98);
  }

  .secondary-btn .btn-text {
    color: #6b7280;
  }

  .primary-btn {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    box-shadow: 0 8rpx 24rpx rgba(102, 126, 234, 0.4);
  }

  .primary-btn:active {
    transform: scale(0.98);
    box-shadow: 0 4rpx 12rpx rgba(102, 126, 234, 0.3);
  }

  .primary-btn .btn-text {
    color: #fff;
  }

  .btn-text {
    font-size: 28rpx;
    font-weight: bold;
  }

  .btn-arrow {
    font-size: 32rpx;
    color: #fff;
    font-weight: bold;
    margin-left: 8rpx;
  }

  /* 表单弹窗 */
  .form-modal-container {
    width: 90%;
    max-width: 650rpx;
    max-height: 80vh;
    background: #fff;
    border-radius: 32rpx;
    padding: 40rpx;
    box-shadow: 0 20rpx 60rpx rgba(0, 0, 0, 0.3);
    animation: modalSlideUp 0.4s ease;
    display: flex;
    flex-direction: column;
  }

  .form-modal-header {
    text-align: center;
    margin-bottom: 32rpx;
  }

  .form-modal-title {
    font-size: 36rpx;
    font-weight: bold;
    color: #1f2937;
    display: block;
    margin-bottom: 12rpx;
  }

  .form-modal-subtitle {
    font-size: 26rpx;
    color: #6b7280;
    display: block;
  }

  .form-scroll {
    flex: 1;
    max-height: 50vh;
    margin-bottom: 24rpx;
  }

  .form-fields {
    padding: 0 8rpx;
  }

  .form-field {
    margin-bottom: 28rpx;
  }

  .field-label {
    display: flex;
    align-items: center;
    margin-bottom: 12rpx;
  }

  .label-text {
    font-size: 28rpx;
    color: #374151;
    font-weight: 500;
  }

  .required-star {
    color: #ef4444;
    margin-left: 4rpx;
    font-size: 28rpx;
  }

  .field-unit {
    font-size: 24rpx;
    color: #9ca3af;
    margin-left: 8rpx;
  }

  .field-input {
    width: 100%;
    height: 88rpx;
    padding: 0 24rpx;
    font-size: 28rpx;
    color: #333;
    background: #f9fafb;
    border: 2rpx solid #e5e7eb;
    border-radius: 16rpx;
    box-sizing: border-box;
    transition: all 0.3s ease;
  }

  .field-input:focus {
    border-color: #667eea;
    background: #fff;
  }

  .field-textarea {
    width: 100%;
    min-height: 160rpx;
    padding: 20rpx 24rpx;
    font-size: 28rpx;
    color: #333;
    background: #f9fafb;
    border: 2rpx solid #e5e7eb;
    border-radius: 16rpx;
    box-sizing: border-box;
    transition: all 0.3s ease;
  }

  .field-textarea:focus {
    border-color: #667eea;
    background: #fff;
  }

  .field-picker {
    width: 100%;
    height: 88rpx;
    padding: 0 24rpx;
    font-size: 28rpx;
    color: #333;
    background: #f9fafb;
    border: 2rpx solid #e5e7eb;
    border-radius: 16rpx;
    box-sizing: border-box;
    display: flex;
    align-items: center;
    justify-content: space-between;
    transition: all 0.3s ease;
  }

  .field-picker.placeholder text:first-child {
    color: #9ca3af;
  }

  .picker-arrow {
    font-size: 20rpx;
    color: #9ca3af;
  }

  .field-error {
    border-color: #ef4444 !important;
  }

  .error-text {
    font-size: 24rpx;
    color: #ef4444;
    margin-top: 8rpx;
    display: block;
  }

  .form-modal-actions {
    display: flex;
    gap: 20rpx;
    padding-top: 16rpx;
  }

  /* AI生成中弹窗 */
  .generating-overlay {
    /* 禁止点击关闭 */
    pointer-events: auto;
  }

  .generating-modal {
    text-align: center;
  }

  .generating-icon-container {
    display: flex;
    justify-content: center;
    margin-bottom: 40rpx;
    position: relative;
  }

  .generating-circle {
    width: 120rpx;
    height: 120rpx;
    border-radius: 50%;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    display: flex;
    align-items: center;
    justify-content: center;
    position: relative;
    z-index: 2;
  }

  .generating-spinner {
    width: 60rpx;
    height: 60rpx;
    border: 6rpx solid rgba(255, 255, 255, 0.3);
    border-top-color: #fff;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    from {
      transform: rotate(0deg);
    }
    to {
      transform: rotate(360deg);
    }
  }

  .generating-glow {
    position: absolute;
    width: 120rpx;
    height: 120rpx;
    border-radius: 50%;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    filter: blur(30rpx);
    opacity: 0.6;
    z-index: 1;
    animation: glowPulse 2s ease-in-out infinite;
  }

  .generating-tips {
    margin-top: 40rpx;
    padding: 0 20rpx;
  }

  .tip-item {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 16rpx 0;
    opacity: 0.4;
    transition: all 0.3s ease;
  }

  .tip-item.tip-active {
    opacity: 1;
  }

  .tip-icon {
    font-size: 28rpx;
    margin-right: 16rpx;
    color: #667eea;
  }

  .tip-item.tip-active .tip-icon {
    color: #10b981;
  }

  .tip-text {
    font-size: 26rpx;
    color: #6b7280;
  }

  .tip-item.tip-active .tip-text {
    color: #1f2937;
    font-weight: 500;
  }
</style>
