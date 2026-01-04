import { http } from '@/utils/request'
import type { Agent } from '@/types'

export async function getAgentList(): Promise<Agent[]> {
  return http.get<Agent[]>('/agents')
}
