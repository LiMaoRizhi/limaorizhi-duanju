import request from './request'
import type { Category, CategoryDTO } from '@/types'

export function listCategories() {
  return request.get<unknown, Category[]>('/admin/categories')
}

export function createCategory(body: CategoryDTO) {
  return request.post('/admin/categories', body)
}

export function updateCategory(id: number, body: CategoryDTO) {
  return request.put(`/admin/categories/${id}`, body)
}

export function deleteCategory(id: number) {
  return request.delete(`/admin/categories/${id}`)
}
