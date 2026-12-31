import { useState } from 'react'
import { Button, Popconfirm, Tag, message } from 'antd'
import { CheckOutlined, DeleteOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons'
import { useAddressMutation, useAddresses } from '../api/hooks'
import type { Address } from '../types'
import { getErrorMessage } from '../lib/api'
import { AddressFormModal } from '../components/addresses/AddressFormModal'
import { EmptyState, ErrorState, LoadingState } from '../components/ui/AsyncState'
import { PageHeader } from '../components/ui/PageHeader'

export default function AddressesPage() {
  const addressesQuery = useAddresses()
  const mutations = useAddressMutation()
  const [open, setOpen] = useState(false)
  const [editing, setEditing] = useState<Address | null>(null)
  const [messageApi, contextHolder] = message.useMessage()
  const run = async (action: () => Promise<unknown>, success: string) => {
    try { await action(); messageApi.success(success) } catch (error) { messageApi.error(getErrorMessage(error)) }
  }
  const openEditor = (address?: Address) => { setEditing(address || null); setOpen(true) }
  return (
    <div className="page-width page-section narrow-section">{contextHolder}
      <PageHeader eyebrow="DELIVERY BOOK" title="收货地址" description="保存常用地址，结算时更从容。地址仅当前账号可见。" action={<Button type="primary" icon={<PlusOutlined />} onClick={() => openEditor()}>新增地址</Button>} />
      {addressesQuery.isLoading ? <LoadingState label="正在读取地址簿…" /> : addressesQuery.isError ? <ErrorState error={addressesQuery.error} onRetry={() => void addressesQuery.refetch()} />
        : addressesQuery.data?.items.length ? <div className="address-grid">{addressesQuery.data.items.map((address) => (
          <article className="address-card" key={address.id}>
            <div className="address-card__title"><h2>{address.recipient}</h2>{address.isDefault && <Tag color="green">默认地址</Tag>}</div>
            <a href={`tel:${address.phone}`}>{address.phone}</a><p>{address.province} {address.city}<br />{address.detail}</p>{address.postalCode && <small>邮编 {address.postalCode}</small>}
            <div className="address-card__actions">
              {!address.isDefault && <Button type="text" icon={<CheckOutlined />} loading={mutations.setDefault.isPending} onClick={() => void run(() => mutations.setDefault.mutateAsync(address.id), '默认地址已更新')}>设为默认</Button>}
              <Button type="text" icon={<EditOutlined />} onClick={() => openEditor(address)}>编辑</Button>
              <Popconfirm title="删除这个收货地址？" description="删除后无法恢复。" okText="删除" cancelText="取消" okButtonProps={{ danger: true }} onConfirm={() => void run(() => mutations.remove.mutateAsync(address.id), '地址已删除')}><Button type="text" danger icon={<DeleteOutlined />}>删除</Button></Popconfirm>
            </div>
          </article>
        ))}</div> : <EmptyState title="还没有收货地址" description="添加一个常用地址，就可以顺畅完成结算。" action={<Button type="primary" icon={<PlusOutlined />} onClick={() => openEditor()}>添加第一个地址</Button>} />}
      <AddressFormModal open={open} address={editing} onClose={() => { setOpen(false); setEditing(null) }} />
    </div>
  )
}
