export interface User {
  id: number
  openId: string
  unionId?: string
  nickname: string
  avatar: string
  createdAt: string
  updatedAt: string
}

// 表单字段选项（用于 select 类型）
export interface FormFieldOption {
  label: string // 显示文本
  value: string // 实际值
}

// 表单字段定义
export interface FormField {
  name: string // 变量名，对应模板中的 {{ .name }}
  label: string // 显示标签
  type: 'input' | 'select' | 'date' | 'number' | 'textarea' // 字段类型
  required: boolean // 是否必填
  placeholder?: string // 占位符
  options?: FormFieldOption[] // select 类型的选项
  defaultValue?: string // 默认值，date 类型可用 "today"
  min?: number // number 类型最小值
  max?: number // number 类型最大值
  unit?: string // 单位（如 cm, kg）
}

export interface Agent {
  id: number
  name: string
  description: string
  prompt: string
  formFields?: FormField[] // 表单字段定义
  model: string
  modelName: string
  isActive: boolean
  usageCount?: number
  createdAt: string
  updatedAt: string
}

export interface Plan {
  id: number
  userId: number
  agentId: number
  description: string
  status: 'active' | 'completed' | 'cancelled'
  completedAt?: string
  createdAt: string
  updatedAt: string
  agent?: Agent
  tasks?: Task[]
  planReport?: PlanReport
}

// 任务步骤
export interface TaskStep {
  name: string
  description: string
}

export interface Task {
  id: number
  planId: number
  userId: number
  type: string
  title: string
  description: string
  steps?: TaskStep[]
  executeAt?: string // 执行时间，如 "19:30"
  status: 'pending' | 'in_progress' | 'completed' | 'cancelled'
  scheduledAt: string
  completedAt?: string
  createdAt: string
  updatedAt: string
  plan?: Plan
}

export interface ReportStat {
  label: string
  value: string | number
  unit?: string
  description?: string
}

export interface PlanReport {
  id: number
  planId: number
  userId: number
  content: string
  aiAnalysis?: string
  industryStats?: ReportStat[]
  tokenUsed: number
  createdAt: string
  updatedAt: string
}

export interface ApiResponse<T = any> {
  code: number
  msg: string
  data?: T
}

// 计划分组，后端返回的分组数据结构
export interface PlanGroup {
  plan: Plan
  tasks: Task[]
}

export interface LoginResult {
  token: string
  user: User
}
