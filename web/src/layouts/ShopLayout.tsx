import { useState } from 'react'
import { Avatar, Badge, Button, Drawer, Dropdown, message } from 'antd'
import {
  HomeOutlined, LogoutOutlined, MenuOutlined, ShoppingCartOutlined, UserOutlined,
} from '@ant-design/icons'
import { Link, NavLink, Outlet, useLocation, useNavigate } from 'react-router'
import { useQueryClient } from '@tanstack/react-query'
import { useCart } from '../api/hooks'
import { authApi } from '../api'
import { useAuthStore } from '../store/auth'
import { useUiStore } from '../store/ui'
import { CartContent } from '../components/cart/CartContent'

const navItems = [
  { to: '/', label: '首页', end: true },
  { to: '/products', label: '全部精酿', end: false },
  { to: '/orders', label: '我的订单', end: false },
]

export function ShopLayout() {
  const [mobileOpen, setMobileOpen] = useState(false)
  const user = useAuthStore((state) => state.user)
  const token = useAuthStore((state) => state.accessToken)
  const clearAuth = useAuthStore((state) => state.clearAuth)
  const { cartOpen, setCartOpen } = useUiStore()
  const cartQuery = useCart()
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const location = useLocation()
  const [messageApi, contextHolder] = message.useMessage()
  const closeMobile = () => setMobileOpen(false)

  const logout = async () => {
    try { await authApi.logout() } catch { /* 本地退出不受网络状态影响 */ }
    clearAuth()
    queryClient.clear()
    messageApi.success('已安全退出')
    navigate('/')
  }

  const navigation = (
    <nav className="shop-nav" aria-label="商城主导航">
      {navItems.map((item) => (
        <NavLink key={item.to} to={item.to} end={item.end} onClick={closeMobile} className={({ isActive }) => isActive ? 'active' : ''}>
          {item.label}
        </NavLink>
      ))}
    </nav>
  )

  return (
    <div className="shop-shell">
      {contextHolder}
      <div className="announcement">全场满 ¥199 免运费 <span>·</span> 新客使用 WELCOME10 享精选优惠</div>
      <header className="shop-header page-width">
        <Button className="mobile-only" type="text" icon={<MenuOutlined />} aria-label="打开导航菜单" onClick={() => setMobileOpen(true)} />
        <Link to="/" className="brand" aria-label="MALT 麦芽商店首页">
          <span className="brand__word">MALT<span>·</span></span>
          <span className="brand__sub">麦芽商店</span>
        </Link>
        <div className="desktop-only">{navigation}</div>
        <div className="shop-header__actions">
          <Badge count={token ? cartQuery.data?.itemCount || 0 : 0} size="small" offset={[-3, 4]}>
            <Button type="text" icon={<ShoppingCartOutlined />} aria-label={`购物车，${token ? cartQuery.data?.itemCount || 0 : 0} 件商品`} onClick={() => token ? setCartOpen(true) : navigate('/login', { state: { from: location.pathname } })} />
          </Badge>
          {token && user ? (
            <Dropdown menu={{
              items: [
                { key: 'profile', icon: <UserOutlined />, label: '个人中心' },
                { key: 'orders', icon: <HomeOutlined />, label: '我的订单' },
                ...(user.role === 'ADMIN' ? [{ key: 'admin', label: '运营后台' as const }] : []),
                { type: 'divider' as const },
                { key: 'logout', icon: <LogoutOutlined />, label: '退出登录', danger: true },
              ],
              onClick: ({ key }) => {
                if (key === 'logout') void logout()
                else navigate(key === 'admin' ? '/admin' : `/${key}`)
              },
            }}>
              <Button type="text" className="user-trigger" aria-label="打开用户菜单"><Avatar size="small">{user.name.slice(0, 1).toUpperCase()}</Avatar><span className="desktop-only">{user.name}</span></Button>
            </Dropdown>
          ) : <Link className="login-link" to="/login">登录</Link>}
        </div>
      </header>
      <main id="main-content" className="shop-main"><Outlet /></main>
      <footer className="shop-footer">
        <div className="page-width shop-footer__grid">
          <div><Link to="/" className="brand brand--footer"><span className="brand__word">MALT<span>·</span></span><span className="brand__sub">麦芽商店</span></Link><p>认真挑选每一杯，让风味有迹可循。</p></div>
          <div><h2>逛一逛</h2><Link to="/products">全部精酿</Link><Link to="/products?featured=true">酿酒师精选</Link></div>
          <div><h2>顾客服务</h2><Link to="/orders">订单查询</Link><Link to="/addresses">收货地址</Link></div>
          <div><h2>品饮提示</h2><p>理性饮酒，未成年人禁止饮酒。<br />冷藏运输建议以商品说明为准。</p></div>
        </div>
        <div className="page-width shop-footer__bottom">© {new Date().getFullYear()} MALT·麦芽商店 <span>为每一个值得庆祝的日常。</span></div>
      </footer>
      <Drawer title="你的购物车" width="min(480px, 100vw)" open={cartOpen} onClose={() => setCartOpen(false)} className="cart-drawer">
        {token ? <CartContent compact onCheckout={() => setCartOpen(false)} /> : null}
      </Drawer>
      <Drawer title={<Link to="/" className="brand" onClick={closeMobile}><span className="brand__word">MALT·</span></Link>} open={mobileOpen} onClose={closeMobile} placement="left" width={300}>
        {navigation}
        <div className="mobile-nav-links">
          <Link to="/profile" onClick={closeMobile}>个人中心</Link>
          <Link to="/addresses" onClick={closeMobile}>地址管理</Link>
          {user?.role === 'ADMIN' && <Link to="/admin" onClick={closeMobile}>运营后台</Link>}
        </div>
      </Drawer>
    </div>
  )
}
