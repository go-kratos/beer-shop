import { Button, Table } from 'antd'
import { ArrowDownOutlined, ArrowUpOutlined, ShoppingOutlined, TeamOutlined } from '@ant-design/icons'
import { Link } from 'react-router'
import { useAdminDashboard } from '../../api/hooks'
import { formatDate, orderStatusText } from '../../lib/format'
import { formatMoney } from '../../lib/money'
import type { Dashboard, Order } from '../../types'
import { ErrorState, LoadingState } from '../../components/ui/AsyncState'
import { OrderStatusTag } from '../../components/ui/OrderStatusTag'
import { PageHeader } from '../../components/ui/PageHeader'

function SalesChart({ trend }: { trend: Dashboard['salesTrend'] }) {
  if (!trend.length) return <div className="chart-empty">有销售记录后，这里会呈现经营趋势。</div>
  const width = 760; const height = 240; const padX = 38; const padY = 30
  const max = Math.max(...trend.map((item) => item.revenueCents), 1)
  const points = trend.map((item, index) => ({
    ...item,
    x: trend.length === 1 ? width / 2 : padX + index * ((width - padX * 2) / (trend.length - 1)),
    y: height - padY - (item.revenueCents / max) * (height - padY * 2),
  }))
  const path = points.map((point, index) => `${index ? 'L' : 'M'} ${point.x} ${point.y}`).join(' ')
  return <div className="sales-chart"><svg viewBox={`0 0 ${width} ${height}`} role="img" aria-labelledby="sales-chart-title sales-chart-desc"><title id="sales-chart-title">近期销售趋势</title><desc id="sales-chart-desc">按日期展示销售收入折线与订单量</desc>{[0.25, 0.5, 0.75, 1].map((ratio) => <line key={ratio} x1={padX} x2={width - padX} y1={padY + (height - padY * 2) * ratio} y2={padY + (height - padY * 2) * ratio} className="chart-grid" />)}<path d={`${path} L ${points.at(-1)?.x} ${height - padY} L ${points[0].x} ${height - padY} Z`} className="chart-area" /><path d={path} className="chart-line" />{points.map((point) => <g key={point.date}><circle cx={point.x} cy={point.y} r="5" className="chart-point"><title>{point.date}：{formatMoney(point.revenueCents)}，{point.orders} 单</title></circle><text x={point.x} y={height - 7} textAnchor="middle">{point.date.slice(5)}</text></g>)}</svg><div className="chart-legend"><span><i />销售收入</span><span>最高单日 {formatMoney(max)}</span></div></div>
}

export default function AdminDashboardPage() {
  const dashboard = useAdminDashboard()
  if (dashboard.isLoading) return <LoadingState label="正在汇总经营数据…" />
  if (dashboard.isError || !dashboard.data) return <ErrorState error={dashboard.error} onRetry={() => void dashboard.refetch()} />
  const data = dashboard.data
  const stats = [
    { label: '累计销售收入', value: formatMoney(data.totalRevenueCents), note: '已支付订单收入', icon: <ArrowUpOutlined /> },
    { label: '全部订单', value: data.totalOrders.toLocaleString(), note: `${data.pendingOrders} 笔待处理`, icon: <ShoppingOutlined /> },
    { label: '注册用户', value: data.totalUsers.toLocaleString(), note: '顾客与管理员', icon: <TeamOutlined /> },
    { label: '在售商品', value: data.totalProducts.toLocaleString(), note: `${data.lowStockProducts} 款库存偏低`, icon: <ArrowDownOutlined /> },
  ]
  return <><PageHeader eyebrow="OVERVIEW" title="经营概览" description="把销售、订单和库存放在同一个清晰视角里。" action={<Button type="primary" href="/admin/products/new">发布新商品</Button>} />
    <div className="stat-grid">{stats.map((stat) => <article className="stat-card" key={stat.label}><div><span>{stat.label}</span>{stat.icon}</div><strong>{stat.value}</strong><p>{stat.note}</p></article>)}</div>
    <div className="dashboard-grid"><section className="admin-panel dashboard-chart"><div className="admin-panel__header"><div><span className="eyebrow">SALES TREND</span><h2>销售趋势</h2></div><span>近期每日表现</span></div><SalesChart trend={data.salesTrend} /></section><section className="admin-panel"><div className="admin-panel__header"><h2>畅销商品</h2><Link to="/admin/products">管理商品</Link></div>{data.topProducts.length ? <ol className="top-products">{data.topProducts.map((product, index) => <li key={product.productId}><span>0{index + 1}</span><div><strong>{product.name}</strong><small>售出 {product.quantity} 件</small></div><b>{formatMoney(product.revenueCents)}</b></li>)}</ol> : <p className="muted-copy">完成订单后显示畅销排行。</p>}</section></div>
    <section className="admin-panel"><div className="admin-panel__header"><h2>最近订单</h2><Link to="/admin/orders">查看全部</Link></div><Table<Order> rowKey="id" dataSource={data.recentOrders} pagination={false} scroll={{ x: 720 }} columns={[
      { title: '订单号', dataIndex: 'orderNo', render: (value: string, order) => <Link to={`/admin/orders/${order.id}`}>{value}</Link> },
      { title: '顾客', key: 'customer', render: (_, order) => order.user?.name || `用户 #${order.userId}` },
      { title: '金额', dataIndex: 'totalCents', render: formatMoney },
      { title: '状态', dataIndex: 'status', render: (status: Order['status']) => <OrderStatusTag status={status} /> },
      { title: '下单时间', dataIndex: 'createdAt', render: (value: string) => formatDate(value) },
      { title: '操作', key: 'action', render: (_, order) => <Link to={`/admin/orders/${order.id}`}>{orderStatusText[order.status]}详情</Link> },
    ]} /></section>
  </>
}
