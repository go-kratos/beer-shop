import { Button, Popconfirm, message } from 'antd'
import { CheckOutlined } from '@ant-design/icons'
import { useOrderAction } from '../../api/hooks'
import { getErrorMessage } from '../../lib/api'
import type { Order, OrderStatus } from '../../types'

const nextActions: Partial<Record<OrderStatus, { status: OrderStatus; label: string; description: string; danger?: boolean }[]>> = {
  PENDING_PAYMENT: [
    { status: 'PAID', label: '确认已支付', description: '确认该订单已完成支付？此操作会推进订单状态。' },
    { status: 'CANCELLED', label: '取消订单', description: '取消后无法恢复，商品库存会释放。', danger: true },
  ],
  PAID: [{ status: 'PROCESSING', label: '开始备货', description: '确认仓库已开始处理该订单？' }],
  PROCESSING: [{ status: 'SHIPPED', label: '确认发货', description: '确认商品已交给配送方？' }],
  SHIPPED: [{ status: 'COMPLETED', label: '完成订单', description: '确认顾客已收到商品并完成订单？' }],
}

export function OrderStatusActions({ order, onUpdated }: { order: Order; onUpdated?: () => void }) {
  const actions = useOrderAction(); const [messageApi, contextHolder] = message.useMessage()
  const available = nextActions[order.status] || []
  const update = async (status: OrderStatus) => {
    try { await actions.advance.mutateAsync({ id: order.id, status }); messageApi.success('订单状态已更新'); onUpdated?.() } catch (error) { messageApi.error(getErrorMessage(error)) }
  }
  if (!available.length) return null
  return <div className="status-actions">{contextHolder}{available.map((action) => <Popconfirm key={action.status} title={action.label} description={action.description} okText="确认" cancelText="返回" okButtonProps={{ danger: action.danger }} onConfirm={() => void update(action.status)}><Button type={action.danger ? 'default' : 'primary'} danger={action.danger} icon={!action.danger ? <CheckOutlined /> : undefined} loading={actions.advance.isPending}>{action.label}</Button></Popconfirm>)}</div>
}
