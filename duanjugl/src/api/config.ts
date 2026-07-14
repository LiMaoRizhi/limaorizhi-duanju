import request from './request'
import type { SystemConfig, SystemConfigUpdateDTO } from '@/types'

export function getConfigs() {
  return request.get<unknown, SystemConfig[]>('/admin/config')
}

export function updateConfig(body: SystemConfigUpdateDTO) {
  return request.put('/admin/config', body)
}
