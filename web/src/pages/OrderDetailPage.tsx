import { Button, Popconfirm, Steps, message } from 'antd'
import { ArrowLeftOutlined, CreditCardOutlined } from '@ant-design/icons'
import { useParams } from 'react-router'
import { useOrder, useOrderAction } from '../api/hooks'
import { getErrorMessage } from '../lib/api'
import { formatDate, orderStatusText, paymentMethodText } from '../lib/format'
import { formatMoney } from '../lib/money'
import { ErrorState, LoadingState } from '../components/ui/AsyncState'
import { OrderStatusTag } from '../components/ui/OrderStatusTag'
import { OrderSummary } from '../components/orders/OrderSummary'
import { ProductImage } from '../components/ui/ProductImage'

const steps = ['PAID', 'PROCESSING', 'SHIPPED', 'COMPLETED']

export default function OrderDetailPage() {
  const { id = '' } = useParams(); const orderQuery = useOrder(id); const actions = useOrderAction(); const [messageApi, contextHolder] = message.useMessage()
  if (orderQuery.isLoading) return <LoadingState label="正在读取订单详情…" />
  if (orderQuery.isError || !orderQuery.data) return <ErrorState error={orderQuery.error} onRetry={() => void orderQuery.refetch()} />
  const order = orderQuery.data
  const run = async (kind: 'pay' | 'cancel') => {
    try { await actions[kind].mutateAsync(order.id); messageApi.success(kind === 'pay' ? '模拟支付成功，订单已进入备货流程' : '订单已取消，库存已释放'); void orderQuery.refetch() } catch (error) { messageApi.error(getErrorMessage(error)) }
  }
  const currentStep = order.status === 'PENDING_PAYMENT' ? -1 : steps.indexOf(order.status)
  return <div className="page-width page-section narrow-section order-detail">{contextHolder}<Button type="link" icon={<ArrowLeftOutlined />} href="/orders">返回订单列表</Button><header className="order-detail__header"><div><span className="eyebrow">ORDER DETAIL</span><h1>订单 {order.orderNo}</h1><p>下单于 {formatDate(order.createdAt)}</p></div><OrderStatusTag status={order.status} /></header>
    {order.status !== 'CANCELLED' && <Steps responsive current={currentStep} items={[{ title: '支付确认' }, { title: '仓库备货' }, { title: '已经发货' }, { title: '订单完成' }]} />}
    {order.status === 'CANCELLED' && <div className="order-cancelled-note">此订单已取消，未支付订单不会产生费用。</div>}
    <div className="order-detail__grid"><div><section className="order-panel"><h2>商品清单</h2>{order.items.map((item) => <div className="order-item" key={item.productId}><ProductImage src={item.imageUrl} alt={item.productName} /><div><strong>{item.productName}</strong><span>SKU {item.sku}</span><span>{formatMoney(item.unitPriceCents)} × {item.quantity}</span></div><b>{formatMoney(item.lineTotalCents)}</b></div>)}</section><section className="order-panel"><h2>配送信息</h2><dl className="detail-list"><div><dt>收货人</dt><dd>{order.shippingAddress.recipient} · {order.shippingAddress.phone}</dd></div><div><dt>地址</dt><dd>{order.shippingAddress.province} {order.shippingAddress.city} {order.shippingAddress.detail}</dd></div><div><dt>支付方式</dt><dd>{paymentMethodText[order.paymentMethod]}（{order.paymentStatus === 'PAID' ? '已支付' : order.paymentStatus === 'REFUNDED' ? '已退款' : '未支付'}）</dd></div><div><dt>当前状态</dt><dd>{orderStatusText[order.status]}</dd></div>{order.remark && <div><dt>订单备注</dt><dd>{order.remark}</dd></div>}{order.couponCode && <div><dt>优惠码</dt><dd>{order.couponCode}</dd></div>}</dl></section></div><aside><OrderSummary data={order} />{order.status === 'PENDING_PAYMENT' && <div className="order-actions"><Popconfirm title="确认完成模拟支付？" description="这是 MOCK 演示支付，不会扣款或收集银行卡信息。" okText="确认支付" cancelText="暂不支付" onConfirm={() => void run('pay')}><Button type="primary" size="large" block icon={<CreditCardOutlined />} loading={actions.pay.isPending}>模拟支付 {formatMoney(order.totalCents)}</Button></Popconfirm><Popconfirm title="确认取消订单？" description="取消后无法恢复，库存将自动释放。" okText="取消订单" cancelText="保留订单" okButtonProps={{ danger: true }} onConfirm={() => void run('cancel')}><Button danger block loading={actions.cancel.isPending}>取消订单</Button></Popconfirm></div>}</aside></div>
  </div>
}
