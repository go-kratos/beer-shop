import { beforeEach, describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { Route, Routes, useLocation } from 'react-router'
import { RequireAdmin, RequireAuth } from '../components/auth/AuthGuard'
import { useAuthStore } from '../store/auth'
import { customer, TestProviders } from './utils'

function LoginProbe() {
  const location = useLocation()
  return <div>登录页：{(location.state as { from?: string } | null)?.from}</div>
}

describe('认证与管理员路由守卫', () => {
  beforeEach(() => { localStorage.clear(); useAuthStore.getState().clearAuth() })

  it('未登录用户跳转登录并保留原目标', () => {
    render(<TestProviders route="/orders?page=2"><Routes><Route element={<RequireAuth />}><Route path="/orders" element={<div>订单内容</div>} /></Route><Route path="/login" element={<LoginProbe />} /></Routes></TestProviders>)
    expect(screen.getByText('登录页：/orders?page=2')).toBeInTheDocument()
    expect(screen.queryByText('订单内容')).not.toBeInTheDocument()
  })

  it('登录顾客可访问受保护页面', () => {
    useAuthStore.getState().setAuth('valid-token', customer)
    render(<TestProviders route="/orders"><Routes><Route element={<RequireAuth />}><Route path="/orders" element={<div>订单内容</div>} /></Route><Route path="/login" element={<LoginProbe />} /></Routes></TestProviders>)
    expect(screen.getByText('订单内容')).toBeInTheDocument()
  })

  it('顾客不能进入后台，管理员可以', () => {
    useAuthStore.getState().setAuth('customer-token', customer)
    const { unmount } = render(<TestProviders route="/admin"><Routes><Route element={<RequireAdmin />}><Route path="/admin" element={<div>后台概览</div>} /></Route></Routes></TestProviders>)
    expect(screen.getByText('这里需要管理员权限')).toBeInTheDocument()
    unmount()
    useAuthStore.getState().setAuth('admin-token', { ...customer, id: 2, role: 'ADMIN' })
    render(<TestProviders route="/admin"><Routes><Route element={<RequireAdmin />}><Route path="/admin" element={<div>后台概览</div>} /></Route></Routes></TestProviders>)
    expect(screen.getByText('后台概览')).toBeInTheDocument()
  })
})
