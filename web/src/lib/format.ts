import dayjs from 'dayjs'
import type { OrderStatus, PaymentMethod, ProductStatus } from '../types'

export const orderStatusText: Record<OrderStatus, string> = {
  PENDING_PAYMENT: '待支付',
  PAID: '已支付',
  PROCESSING: '备货中',
  SHIPPED: '已发货',
  COMPLETED: '已完成',
  CANCELLED: '已取消',
}

export const orderStatusColor: Record<OrderStatus, string> = {
  PENDING_PAYMENT: 'gold',
  PAID: 'green',
  PROCESSING: 'blue',
  SHIPPED: 'geekblue',
  COMPLETED: 'default',
  CANCELLED: 'red',
}

export const productStatusText: Record<ProductStatus, string> = {
  ACTIVE: '在售',
  DRAFT: '草稿',
  ARCHIVED: '已归档',
}

export const paymentMethodText: Record<PaymentMethod, string> = {
  MOCK: '模拟支付',
  CASH_ON_DELIVERY: '货到付款',
}

export function formatDate(value?: string, withTime = true): string {
  if (!value) return '—'
  const date = dayjs(value)
  if (!date.isValid()) return '—'
  return date.format(withTime ? 'YYYY年MM月DD日 HH:mm' : 'YYYY年MM月DD日')
}
