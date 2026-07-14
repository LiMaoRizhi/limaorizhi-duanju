export interface DictItem {
  label: string
  value: number
  type: 'primary' | 'success' | 'warning' | 'danger' | 'info'
}

// 短剧状态:0 未发布 / 1 已发布 / 2 下架
export const dramaStatusDict: DictItem[] = [
  { label: '未发布', value: 0, type: 'info' },
  { label: '已发布', value: 1, type: 'success' },
  { label: '已下架', value: 2, type: 'danger' },
]

// 用户状态:0 禁用 / 1 正常
export const userStatusDict: DictItem[] = [
  { label: '禁用', value: 0, type: 'danger' },
  { label: '正常', value: 1, type: 'success' },
]

// 分类状态
export const categoryStatusDict: DictItem[] = [
  { label: '禁用', value: 0, type: 'danger' },
  { label: '正常', value: 1, type: 'success' },
]

// 性别:0 未知 / 1 男 / 2 女
export const genderDict: DictItem[] = [
  { label: '未知', value: 0, type: 'info' },
  { label: '男', value: 1, type: 'primary' },
  { label: '女', value: 2, type: 'warning' },
]

// 是否免费:0 付费 / 1 免费
export const freeDict: DictItem[] = [
  { label: '付费', value: 0, type: 'warning' },
  { label: '免费', value: 1, type: 'success' },
]

// 申诉状态:0 待处理 / 1 已通过 / 2 已拒绝
export const appealStatusDict: DictItem[] = [
  { label: '待处理', value: 0, type: 'warning' },
  { label: '已通过', value: 1, type: 'success' },
  { label: '已拒绝', value: 2, type: 'danger' },
]

// 申诉类型映射
export const appealTypeMap: Record<string, string> = {
  ban: '账号封禁',
  account: '账号异常',
  other: '其他',
}

// 订单状态:0 待支付 / 1 已支付 / 2 已关闭 / 3 已退款
export const orderStatusDict: DictItem[] = [
  { label: '待支付', value: 0, type: 'warning' },
  { label: '已支付', value: 1, type: 'success' },
  { label: '已关闭', value: 2, type: 'info' },
  { label: '已退款', value: 3, type: 'danger' },
]

// 订单类型映射
export const orderSubjectTypeMap: Record<string, string> = {
  vip: 'VIP会员',
  drama: '短剧解锁',
}

export function orderSubjectTypeLabel(type: string): string {
  return orderSubjectTypeMap[type] || type
}

export function appealTypeLabel(type: string): string {
  return appealTypeMap[type] || type
}

export function findDict(dict: DictItem[], value: number): DictItem | undefined {
  return dict.find((item) => item.value === value)
}

export function dictLabel(dict: DictItem[], value: number): string {
  return findDict(dict, value)?.label || '-'
}

export function dictType(dict: DictItem[], value: number): DictItem['type'] {
  return findDict(dict, value)?.type || 'info'
}

// 类型别名,供组件 prop 使用
export type TagType = DictItem['type']
