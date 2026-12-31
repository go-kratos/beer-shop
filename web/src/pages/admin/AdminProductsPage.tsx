import { useState } from 'react'
import { Button, Form, Input, Popconfirm, Table, Tag, message } from 'antd'
import { EditOutlined, PlusOutlined, SearchOutlined } from '@ant-design/icons'
import { Link } from 'react-router'
import { useAdminProducts, useProductMutation } from '../../api/hooks'
import { getErrorMessage } from '../../lib/api'
import { productStatusText } from '../../lib/format'
import { formatMoney } from '../../lib/money'
import type { Product } from '../../types'
import { ErrorState, LoadingState } from '../../components/ui/AsyncState'
import { PageHeader } from '../../components/ui/PageHeader'
import { ProductImage } from '../../components/ui/ProductImage'

export default function AdminProductsPage() {
  const [page, setPage] = useState(1); const [search, setSearch] = useState('')
  const products = useAdminProducts({ page, pageSize: 10, search: search || undefined }); const mutations = useProductMutation(); const [messageApi, contextHolder] = message.useMessage()
  const archive = async (product: Product) => { try { await mutations.archive.mutateAsync(product.id); messageApi.success(`「${product.name}」已归档`) } catch (error) { messageApi.error(getErrorMessage(error)) } }
  return <>{contextHolder}<PageHeader eyebrow="CATALOG" title="商品管理" description="维护商品档案、价格、库存与上架状态。归档不会丢失历史订单快照。" action={<Button type="primary" icon={<PlusOutlined />} href="/admin/products/new">新建商品</Button>} />
    <section className="admin-panel"><Form className="admin-table-filter" initialValues={{ search }} onFinish={(values: { search?: string }) => { setPage(1); setSearch(values.search?.trim() || '') }}><Form.Item name="search" noStyle><Input allowClear prefix={<SearchOutlined />} placeholder="搜索商品名称、SKU 或风格" aria-label="搜索后台商品" /></Form.Item><Button type="primary" htmlType="submit">搜索</Button>{search && <Button onClick={() => { setSearch(''); setPage(1) }}>清除</Button>}</Form>
      {products.isLoading ? <LoadingState /> : products.isError ? <ErrorState error={products.error} onRetry={() => void products.refetch()} /> : <Table<Product> rowKey="id" dataSource={products.data?.items} scroll={{ x: 1050 }} pagination={{ current: page, pageSize: 10, total: products.data?.total || 0, showSizeChanger: false, onChange: setPage, showTotal: (total) => `共 ${total} 款商品` }} columns={[
        { title: '商品', key: 'product', width: 290, render: (_, product) => <div className="admin-product-cell"><ProductImage src={product.imageUrl} alt="" /><div><Link to={`/admin/products/${product.id}/edit`}><strong>{product.name}</strong></Link><span>{product.sku}</span><small>{product.style} · {product.origin}</small></div></div> },
        { title: '价格', dataIndex: 'priceCents', render: (value: number, product) => <div className="table-price"><strong>{formatMoney(value)}</strong>{product.compareAtPriceCents > value && <del>{formatMoney(product.compareAtPriceCents)}</del>}</div> },
        { title: '库存', dataIndex: 'stock', render: (stock: number) => <span className={stock < 10 ? 'stock-warning' : ''}>{stock} 件</span> },
        { title: '状态', dataIndex: 'status', render: (status: Product['status'], product) => <><Tag color={status === 'ACTIVE' ? 'green' : status === 'DRAFT' ? 'gold' : 'default'}>{productStatusText[status]}</Tag>{product.featured && <Tag>精选</Tag>}</> },
        { title: '参数', key: 'spec', render: (_, product) => `${product.abv}% · ${product.volumeMl}ml` },
        { title: '操作', key: 'actions', fixed: 'right', width: 180, render: (_, product) => <div className="table-actions"><Link to={`/admin/products/${product.id}/edit`}><EditOutlined /> 编辑</Link>{product.status !== 'ARCHIVED' && <Popconfirm title={`归档「${product.name}」？`} description="归档后顾客端不再展示，历史订单仍会保留商品快照。" okText="确认归档" cancelText="取消" onConfirm={() => void archive(product)}><Button type="text" danger>归档</Button></Popconfirm>}</div> },
      ]} />}
    </section></>
}
