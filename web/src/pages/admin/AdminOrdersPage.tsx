import { useState } from 'react'
import { Button, Form, Input, Select, Table } from 'antd'
import { SearchOutlined } from '@ant-design/icons'
import { Link } from 'react-router'
import { useAdminOrders } from '../../api/hooks'
import { formatDate, orderStatusText, paymentMethodText } from '../../lib/format'
import { formatMoney } from '../../lib/money'
import type { Order, OrderStatus } from '../../types'
import { ErrorState, LoadingState } from '../../components/ui/AsyncState'
import { OrderStatusTag } from '../../components/ui/OrderStatusTag'
import { PageHeader } from '../../components/ui/PageHeader'

export default function AdminOrdersPage() {
  const [page, setPage] = useState(1); const [search, setSearch] = useState(''); const [status, setStatus] = useState<OrderStatus>()
  const orders = useAdminOrders({ page, pageSize: 10, search: search || undefined, status })
  return <><PageHeader eyebrow="FULFILMENT" title="订单管理" description="查找订单、核对配送信息，并按状态机逐步完成交付。" />
    <section className="admin-panel"><Form className="admin-table-filter" initialValues={{ search }} onFinish={(values: { search?: string }) => { setPage(1); setSearch(values.search?.trim() || '') }}><Form.Item name="search" noStyle><Input allowClear prefix={<SearchOutlined />} placeholder="搜索订单号或顾客信息" aria-label="搜索后台订单" /></Form.Item><Button type="primary" htmlType="submit">搜索</Button><Select<OrderStatus | ''> allowClear value={status || ''} onChange={(value) => { setPage(1); setStatus(value || undefined) }} aria-label="按订单状态筛选" options={[{ value: '', label: '全部状态' }, ...Object.entries(orderStatusText).map(([value, label]) => ({ value: value as OrderStatus, label }))]} /></Form>
      {orders.isLoading ? <LoadingState /> : orders.isError ? <ErrorState error={orders.error} onRetry={() => void orders.refetch()} /> : <Table<Order> rowKey="id" dataSource={orders.data?.items} scroll={{ x: 1000 }} pagination={{ current: page, pageSize: 10, total: orders.data?.total || 0, showSizeChanger: false, onChange: setPage, showTotal: (total) => `共 ${total} 笔订单` }} columns={[
        { title: '订单', dataIndex: 'orderNo', width: 220, render: (value: string, order) => <div className="table-order"><Link to={`/admin/orders/${order.id}`}>{value}</Link><span>{formatDate(order.createdAt)}</span></div> },
        { title: '顾客', key: 'user', render: (_, order) => <div className="table-order"><strong>{order.user?.name || `用户 #${order.userId}`}</strong><span>{order.user?.email}</span></div> },
        { title: '商品', key: 'items', render: (_, order) => `${order.items.length} 款 / ${order.items.reduce((sum, item) => sum + item.quantity, 0)} 件` },
        { title: '金额', dataIndex: 'totalCents', render: formatMoney },
        { title: '支付', dataIndex: 'paymentMethod', render: (method: Order['paymentMethod'], order) => <div className="table-order"><span>{paymentMethodText[method]}</span><small>{order.paymentStatus === 'PAID' ? '已支付' : order.paymentStatus === 'REFUNDED' ? '已退款' : '未支付'}</small></div> },
        { title: '状态', dataIndex: 'status', render: (value: OrderStatus) => <OrderStatusTag status={value} /> },
        { title: '操作', key: 'action', fixed: 'right', render: (_, order) => <Button type="link" href={`/admin/orders/${order.id}`}>处理订单</Button> },
      ]} />}
    </section></>
}
