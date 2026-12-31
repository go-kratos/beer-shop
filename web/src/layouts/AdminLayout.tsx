import { useState } from 'react'
import { Avatar, Button, Drawer } from 'antd'
import {
  DashboardOutlined, LogoutOutlined, MenuOutlined, OrderedListOutlined, ShopOutlined,
  ShoppingOutlined, TeamOutlined,
} from '@ant-design/icons'
import { Link, NavLink, Outlet, useNavigate } from 'react-router'
import { useQueryClient } from '@tanstack/react-query'
import { authApi } from '../api'
import { useAuthStore } from '../store/auth'

const adminNav = [
  { to: '/admin', label: '经营概览', icon: <DashboardOutlined />, end: true },
  { to: '/admin/products', label: '商品管理', icon: <ShoppingOutlined />, end: false },
  { to: '/admin/orders', label: '订单管理', icon: <OrderedListOutlined />, end: false },
  { to: '/admin/users', label: '用户管理', icon: <TeamOutlined />, end: false },
]

export function AdminLayout() {
  const user = useAuthStore((state) => state.user)
  const clearAuth = useAuthStore((state) => state.clearAuth)
  const [open, setOpen] = useState(false)
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const logout = async () => {
    try { await authApi.logout() } catch { /* 始终清理本地凭证 */ }
    clearAuth()
    queryClient.clear()
    navigate('/login')
  }
  const navigation = (
    <nav className="admin-nav" aria-label="后台主导航">
      <span className="admin-nav__label">工作台</span>
      {adminNav.map((item) => (
        <NavLink key={item.to} to={item.to} end={item.end} onClick={() => setOpen(false)} className={({ isActive }) => isActive ? 'active' : ''}>
          {item.icon}<span>{item.label}</span>
        </NavLink>
      ))}
      <span className="admin-nav__label admin-nav__label--second">快捷入口</span>
      <Link to="/" target="_blank"><ShopOutlined /><span>打开商城</span></Link>
    </nav>
  )
  return (
    <div className="admin-shell">
      <aside className="admin-sidebar desktop-only">
        <Link to="/admin" className="brand brand--admin"><span className="brand__word">MALT<span>·</span></span><span className="brand__sub">运营工作台</span></Link>
        {navigation}
        <div className="admin-sidebar__note"><span>MALT STUDIO</span><p>用清晰的数据，照顾每一次交付。</p></div>
      </aside>
      <div className="admin-workspace">
        <header className="admin-topbar">
          <Button className="mobile-only" type="text" icon={<MenuOutlined />} aria-label="打开后台导航" onClick={() => setOpen(true)} />
          <div><span className="admin-topbar__crumb">MALT / 运营后台</span><strong>让每一单妥帖抵达</strong></div>
          <div className="admin-topbar__user"><Avatar>{user?.name.slice(0, 1).toUpperCase()}</Avatar><div className="desktop-only"><strong>{user?.name}</strong><span>管理员</span></div><Button type="text" icon={<LogoutOutlined />} aria-label="退出登录" onClick={() => void logout()} /></div>
        </header>
        <main id="main-content" className="admin-main"><Outlet /></main>
      </div>
      <Drawer open={open} onClose={() => setOpen(false)} placement="left" width={290} title="MALT·运营后台">{navigation}</Drawer>
    </div>
  )
}
