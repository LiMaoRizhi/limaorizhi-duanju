import request from './request'
import type { PageData, Order, OrderQuery } from '@/types'

export function listOrders(params: OrderQuery) {
  return request.get<unknown, PageData<Order>>('/admin/orders', { params })
}
