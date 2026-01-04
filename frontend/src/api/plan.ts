import { http } from '@/utils/request'
import type { Plan, PlanReport } from '@/types'

export async function createPlan(data: {
  agentId: number
  description: string
  chatRecords: string[]
  formData?: Record<string, string> // 表单数据
}): Promise<Plan> {
  return http.post<Plan>('/plans', data)
}

export async function getPlanList(status?: string): Promise<Plan[]> {
  const params = status ? { status } : {}
  return http.get<Plan[]>('/plans', params)
}

export async function getPlan(id: number): Promise<Plan> {
  return http.get<Plan>(`/plans/${id}`)
}

export async function completePlan(id: number): Promise<PlanReport> {
  return http.post<PlanReport>(`/plans/${id}/complete`)
}
