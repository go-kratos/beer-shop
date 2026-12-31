import { Avatar, Button } from 'antd'
import { EnvironmentOutlined, OrderedListOutlined, RightOutlined, UserOutlined } from '@ant-design/icons'
import { Link } from 'react-router'
import { useAddresses, useOrders } from '../api/hooks'
import { useAuthStore } from '../store/auth'
import { formatDate } from '../lib/format'
import { PageHeader } from '../components/ui/PageHeader'

export default function ProfilePage() {
  const user = useAuthStore((state) => state.user); const addresses = useAddresses(); const orders = useOrders({ page: 1, pageSize: 1 })
  return <div className="page-width page-section narrow-section"><PageHeader eyebrow="MY MALT" title="个人中心" description="你的账号、地址与品饮旅程，都收在这里。" />
    <section className="profile-hero"><Avatar size={80}>{user?.name.slice(0, 1).toUpperCase()}</Avatar><div><span>{user?.role === 'ADMIN' ? 'MALT 管理员' : 'MALT 会员'}</span><h2>{user?.name}</h2><p>{user?.email}</p></div><div className="profile-hero__since">加入于<br /><strong>{formatDate(user?.createdAt, false)}</strong></div></section>
    <div className="profile-grid"><Link to="/orders" className="profile-link-card"><OrderedListOutlined /><div><h2>我的订单</h2><p>{orders.data ? `共 ${orders.data.total} 笔订单` : '查看全部订单与物流状态'}</p></div><RightOutlined /></Link><Link to="/addresses" className="profile-link-card"><EnvironmentOutlined /><div><h2>地址簿</h2><p>{addresses.data ? `已保存 ${addresses.data.items.length} 个地址` : '管理你的常用收货地址'}</p></div><RightOutlined /></Link><div className="profile-link-card"><UserOutlined /><div><h2>账号安全</h2><p>登录凭证仅用于同源 API 鉴权；退出后会清除本地会话与缓存。</p></div></div></div>
    {user?.role === 'ADMIN' && <Button type="primary" href="/admin">进入运营后台</Button>}
  </div>
}
