import request from './request'
import type { Stats } from '@/types'

export function getStats() {
  return request.get<unknown, Stats>('/admin/stats')
}
