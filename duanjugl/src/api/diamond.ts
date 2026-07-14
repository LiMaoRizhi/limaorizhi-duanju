import request from './request'
import type { PageData, DiamondTransaction, DiamondTransactionQuery, AdminDiamondAdjustDTO } from '@/types'

export function listDiamondTransactions(params: DiamondTransactionQuery) {
  return request.get<unknown, PageData<DiamondTransaction>>('/admin/diamonds/transactions', { params })
}

export function adjustUserDiamonds(userId: number, body: AdminDiamondAdjustDTO) {
  return request.post(`/admin/users/${userId}/diamonds`, body)
}
