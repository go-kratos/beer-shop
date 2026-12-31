import { Tag } from 'antd'
import { orderStatusColor, orderStatusText } from '../../lib/format'
import type { OrderStatus } from '../../types'

export function OrderStatusTag({ status }: { status: OrderStatus }) {
  return <Tag color={orderStatusColor[status]}>{orderStatusText[status]}</Tag>
}
