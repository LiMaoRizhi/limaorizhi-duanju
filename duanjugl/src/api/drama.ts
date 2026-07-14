import request from './request'
import type {
  PageData,
  Drama,
  DramaQuery,
  DramaCreateDTO,
  DramaUpdateDTO,
  DramaPublishDTO,
} from '@/types'

export function listDramas(params: DramaQuery) {
  return request.get<unknown, PageData<Drama>>('/admin/dramas', { params })
}

export function getDrama(id: number) {
  return request.get<unknown, Drama>(`/admin/dramas/${id}`)
}

export function createDrama(body: DramaCreateDTO) {
  return request.post('/admin/dramas', body)
}

export function updateDrama(id: number, body: DramaUpdateDTO) {
  return request.put(`/admin/dramas/${id}`, body)
}

export function deleteDrama(id: number) {
  return request.delete(`/admin/dramas/${id}`)
}

export function updateDramaStatus(id: number, status: 0 | 1 | 2) {
  return request.put(`/admin/dramas/${id}/status`, { status })
}

export function publishDrama(body: DramaPublishDTO) {
  return request.post<unknown, Drama>('/admin/dramas/publish', body)
}
