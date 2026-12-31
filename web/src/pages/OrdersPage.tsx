import { useState } from 'react'
import { Button, Pagination } from 'antd'
import { ArrowRightOutlined } from '@ant-design/icons'
import { Link } from 'react-router'
import { useOrders } from '../api/hooks'
import { formatDate, paymentMethodText } from '../lib/format'
import { formatMoney } from '../lib/money'
import { EmptyState, ErrorState, LoadingState } from '../components/ui/AsyncState'
import { OrderStatusTag } from '../components/ui/OrderStatusTag'
import { PageHeader } from '../components/ui/PageHeader'
import { ProductImage } from '../components/ui/ProductImage'

export default function OrdersPage() {
  const [page, setPage] = useState(1); const ordersQuery = useOrders({ page, pageSize: 6 })
  return <div className="page-width page-section narrow-section"><PageHeader eyebrow="YOUR ORDERS" title="我的订单" description="从下单到送达，每一步都清晰可见。" />
    {ordersQuery.isLoading ? <LoadingState label="正在整理你的订单…" /> : ordersQuery.isError ? <ErrorState error={ordersQuery.error} onRetry={() => void ordersQuery.refetch()} /> : ordersQuery.data?.items.length ? <><div className="order-list">{ordersQuery.data.items.map((order) => <article className="order-card" key={order.id}><header><div><span>下单时间 {formatDate(order.createdAt)}</span><strong>订单号 {order.orderNo}</strong></div><OrderStatusTag status={order.status} /></header><div className="order-card__body"><div className="order-card__products">{order.items.map((item) => <ProductImage key={item.productId} src={item.imageUrl} alt={item.productName} />)}<div><strong>{order.items[0]?.productName}{order.items.length > 1 ? ` 等 ${order.items.length} 款` : ''}</strong><span>{paymentMethodText[order.paymentMethod]}</span></div></div><div className="order-card__total"><span>实付金额</span><strong>{formatMoney(order.totalCents)}</strong></div><Button type="primary" ghost href={`/orders/${order.id}`}>{order.status === 'PENDING_PAYMENT' ? '去支付' : '查看详情'} <ArrowRightOutlined /></Button></div></article>)}</div><Pagination className="catalog-pagination" current={page} total={ordersQuery.data.total} pageSize={6} onChange={setPage} /></> : <EmptyState title="还没有订单" description="第一杯值得期待的啤酒，从逛逛酒架开始。" action={<Button type="primary" href="/products">发现精酿</Button>} />}
    <div className="orders-help"><span>需要帮助？</span><Link to="/addresses">管理收货地址</Link><span>·</span><span>取消仅适用于待支付订单</span></div>
  </div>
}
