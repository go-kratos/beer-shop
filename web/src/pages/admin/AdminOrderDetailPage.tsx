import { Button, Descriptions } from 'antd'
import { ArrowLeftOutlined } from '@ant-design/icons'
import { useParams } from 'react-router'
import { useOrder } from '../../api/hooks'
import { formatDate, paymentMethodText } from '../../lib/format'
import { formatMoney } from '../../lib/money'
import { ErrorState, LoadingState } from '../../components/ui/AsyncState'
import { OrderStatusTag } from '../../components/ui/OrderStatusTag'
import { PageHeader } from '../../components/ui/PageHeader'
import { ProductImage } from '../../components/ui/ProductImage'
import { OrderSummary } from '../../components/orders/OrderSummary'
import { OrderStatusActions } from '../../components/admin/OrderStatusActions'

export default function AdminOrderDetailPage() {
  const { id = '' } = useParams(); const orderQuery = useOrder(id, true)
  if (orderQuery.isLoading) return <LoadingState label="正在读取完整订单…" />
  if (orderQuery.isError || !orderQuery.data) return <ErrorState error={orderQuery.error} onRetry={() => void orderQuery.refetch()} />
  const order = orderQuery.data
  return <><Button type="link" icon={<ArrowLeftOutlined />} href="/admin/orders">返回订单列表</Button><PageHeader eyebrow="ORDER OPERATIONS" title={order.orderNo} description={`创建于 ${formatDate(order.createdAt)}`} action={<OrderStatusTag status={order.status} />} />
    <OrderStatusActions order={order} onUpdated={() => void orderQuery.refetch()} />
    <div className="order-detail__grid admin-order-detail"><div><section className="admin-panel"><h2>商品与金额快照</h2>{order.items.map((item) => <div className="order-item" key={item.productId}><ProductImage src={item.imageUrl} alt={item.productName} /><div><strong>{item.productName}</strong><span>SKU {item.sku}</span><span>{formatMoney(item.unitPriceCents)} × {item.quantity}</span></div><b>{formatMoney(item.lineTotalCents)}</b></div>)}<OrderSummary data={order} /></section><section className="admin-panel"><h2>配送信息</h2><Descriptions column={{ xs: 1, sm: 2 }} items={[{ key: 'recipient', label: '收货人', children: order.shippingAddress.recipient }, { key: 'phone', label: '联系电话', children: order.shippingAddress.phone }, { key: 'address', label: '收货地址', span: 2, children: `${order.shippingAddress.province} ${order.shippingAddress.city} ${order.shippingAddress.detail}` }, { key: 'remark', label: '订单备注', span: 2, children: order.remark || '无' }]} /></section></div>
      <aside><section className="admin-panel"><h2>顾客档案</h2><Descriptions column={1} items={[{ key: 'name', label: '姓名', children: order.user?.name || `用户 #${order.userId}` }, { key: 'email', label: '邮箱', children: order.user?.email || '—' }, { key: 'id', label: '用户 ID', children: order.userId }]} /></section><section className="admin-panel"><h2>支付信息</h2><Descriptions column={1} items={[{ key: 'method', label: '支付方式', children: paymentMethodText[order.paymentMethod] }, { key: 'status', label: '支付状态', children: order.paymentStatus }, { key: 'paidAt', label: '支付时间', children: formatDate(order.paidAt) }, { key: 'coupon', label: '优惠码', children: order.couponCode || '未使用' }]} /></section></aside></div></>
}
