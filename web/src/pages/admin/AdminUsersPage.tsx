import { useState } from 'react'
import { Avatar, Button, Form, Input, Popconfirm, Table, Tag, message } from 'antd'
import { SearchOutlined } from '@ant-design/icons'
import { useAdminUsers, useSetUserActive } from '../../api/hooks'
import { useAuthStore } from '../../store/auth'
import { getErrorMessage } from '../../lib/api'
import { formatDate } from '../../lib/format'
import type { User } from '../../types'
import { ErrorState, LoadingState } from '../../components/ui/AsyncState'
import { PageHeader } from '../../components/ui/PageHeader'

export default function AdminUsersPage() {
  const currentUser = useAuthStore((state) => state.user); const [page, setPage] = useState(1); const [search, setSearch] = useState('')
  const users = useAdminUsers({ page, pageSize: 10, search: search || undefined }); const setActive = useSetUserActive(); const [messageApi, contextHolder] = message.useMessage()
  const toggle = async (user: User) => { try { await setActive.mutateAsync({ id: user.id, active: !user.active }); messageApi.success(user.active ? `已停用 ${user.name}` : `已启用 ${user.name}`) } catch (error) { messageApi.error(getErrorMessage(error)) } }
  return <>{contextHolder}<PageHeader eyebrow="COMMUNITY" title="用户管理" description="查看注册用户并管理账号状态。不能停用当前登录的管理员账号。" />
    <section className="admin-panel"><Form className="admin-table-filter" initialValues={{ search }} onFinish={(values: { search?: string }) => { setPage(1); setSearch(values.search?.trim() || '') }}><Form.Item name="search" noStyle><Input allowClear prefix={<SearchOutlined />} placeholder="搜索姓名或邮箱" aria-label="搜索用户" /></Form.Item><Button type="primary" htmlType="submit">搜索</Button>{search && <Button onClick={() => { setSearch(''); setPage(1) }}>清除</Button>}</Form>
      {users.isLoading ? <LoadingState /> : users.isError ? <ErrorState error={users.error} onRetry={() => void users.refetch()} /> : <Table<User> rowKey="id" dataSource={users.data?.items} scroll={{ x: 850 }} pagination={{ current: page, pageSize: 10, total: users.data?.total || 0, showSizeChanger: false, onChange: setPage, showTotal: (total) => `共 ${total} 位用户` }} columns={[
        { title: '用户', key: 'user', width: 280, render: (_, user) => <div className="user-cell"><Avatar>{user.name.slice(0, 1).toUpperCase()}</Avatar><div><strong>{user.name}{user.id === currentUser?.id && <Tag>当前账号</Tag>}</strong><span>{user.email}</span></div></div> },
        { title: '角色', dataIndex: 'role', render: (role: User['role']) => <Tag color={role === 'ADMIN' ? 'green' : 'blue'}>{role === 'ADMIN' ? '管理员' : '顾客'}</Tag> },
        { title: '状态', dataIndex: 'active', render: (active: boolean) => <span className={active ? 'account-active' : 'account-inactive'}><i />{active ? '正常' : '已停用'}</span> },
        { title: '注册时间', dataIndex: 'createdAt', render: (value: string) => formatDate(value) },
        { title: '操作', key: 'action', fixed: 'right', render: (_, user) => user.id === currentUser?.id ? <span className="muted-copy">不可停用自身</span> : <Popconfirm title={user.active ? `停用 ${user.name}？` : `重新启用 ${user.name}？`} description={user.active ? '停用后该账号将无法登录和访问受保护接口。' : '启用后该账号可以重新登录。'} okText={user.active ? '确认停用' : '确认启用'} cancelText="取消" okButtonProps={{ danger: user.active }} onConfirm={() => void toggle(user)}><Button type="link" danger={user.active} loading={setActive.isPending}>{user.active ? '停用账号' : '启用账号'}</Button></Popconfirm> },
      ]} />}
    </section></>
}
