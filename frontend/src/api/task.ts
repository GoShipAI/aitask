import { http } from '@/utils/request'
import type { Task, PlanGroup } from '@/types'

export async function getTaskList(date?: string): Promise<PlanGroup[]> {
  return http.get<PlanGroup[]>('/tasks', { date })
}

export async function getTask(id: number): Promise<Task> {
  return http.get<Task>(`/tasks/${id}`)
}

export async function updateTaskStatus(id: number, status: string): Promise<Task> {
  return http.put<Task>(`/tasks/${id}/status`, { status })
}
