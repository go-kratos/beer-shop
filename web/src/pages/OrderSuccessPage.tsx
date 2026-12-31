import { Button, Result } from 'antd'
import { useParams } from 'react-router'
import { useOrder } from '../api/hooks'
import { formatMoney } from '../lib/money'
import { ErrorState, LoadingState } from '../components/ui/AsyncState'

export default function OrderSuccessPage() {
  const { id = '' } = useParams(); const orderQuery = useOrder(id)
  if (orderQuery.isLoading) return <LoadingState label="正在确认订单结果…" />
  if (orderQuery.isError || !orderQuery.data) return <ErrorState error={orderQuery.error} onRetry={() => void orderQuery.refetch()} />
  const order = orderQuery.data
  return <div className="page-width page-section"><Result status="success" title="订单已经妥帖收下" subTitle={<span>订单号 <strong>{order.orderNo}</strong><br />{order.status === 'PENDING_PAYMENT' ? '请完成模拟支付，我们会尽快为你备货。' : '货到付款订单已进入备货流程，请留意配送信息。'}</span>} extra={[<Button type="primary" href={`/orders/${order.id}`} key="detail">{order.status === 'PENDING_PAYMENT' ? '去支付' : '查看订单'}</Button>, <Button href="/products" key="shop">继续选购</Button>]} /><div className="order-success-receipt"><span>订单金额</span><strong>{formatMoney(order.totalCents)}</strong><span>收货人</span><strong>{order.shippingAddress.recipient} · {order.shippingAddress.phone}</strong></div></div>
}
