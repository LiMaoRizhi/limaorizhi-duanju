import request from './request'
import type { VIPPlan, VIPPlanDTO, VIPPlanUpdateDTO } from '@/types'

export function listVIPPlans() {
  return request.get<unknown, VIPPlan[]>('/admin/vip/plans')
}

export function createVIPPlan(body: VIPPlanDTO) {
  return request.post('/admin/vip/plans', body)
}

export function updateVIPPlan(id: number, body: VIPPlanUpdateDTO) {
  return request.put(`/admin/vip/plans/${id}`, body)
}

export function deleteVIPPlan(id: number) {
  return request.delete(`/admin/vip/plans/${id}`)
}
