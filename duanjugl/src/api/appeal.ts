import request from './request'
import type { PageData, Appeal, AppealUpdateDTO } from '@/types'

export function listAppeals(params: { page: number; size: number; status?: number }) {
  return request.get<unknown, PageData<Appeal>>('/admin/appeals', { params })
}

export function updateAppeal(id: number, body: AppealUpdateDTO) {
  return request.put(`/admin/appeals/${id}`, body)
}
