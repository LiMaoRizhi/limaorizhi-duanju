import request from './request'
import type { PageData, User, UserDetail, AdminUserCreateDTO, AdminUserUpdateDTO } from '@/types'

export function listUsers(params: { page: number; size: number; keyword?: string }) {
  return request.get<unknown, PageData<User>>('/admin/users', { params })
}

export function getUserDetail(id: number) {
  return request.get<unknown, UserDetail>(`/admin/users/${id}/detail`)
}

export function createUser(body: AdminUserCreateDTO) {
  return request.post('/admin/users', body)
}

export function updateUser(id: number, body: AdminUserUpdateDTO) {
  return request.put(`/admin/users/${id}`, body)
}

export function deleteUser(id: number) {
  return request.delete(`/admin/users/${id}`)
}
