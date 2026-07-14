import request from './request'
import type { LoginResult } from '@/types'

export function login(body: { username: string; password: string }) {
  return request.post<unknown, LoginResult>('/admin/login', body)
}

export function getMe() {
  return request.get<unknown, { username: string; role: string }>('/admin/me')
}

export function logout() {
  return request.post('/admin/logout')
}
