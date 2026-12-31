import { Button, Result } from 'antd'
import { Navigate, Outlet, useLocation } from 'react-router'
import { useAuthStore } from '../../store/auth'
import { LoadingState } from '../ui/AsyncState'

export function RequireAuth() {
  const token = useAuthStore((state) => state.accessToken)
  const location = useLocation()
  if (!token) return <Navigate to="/login" replace state={{ from: `${location.pathname}${location.search}` }} />
  return <Outlet />
}

export function RequireAdmin() {
  const token = useAuthStore((state) => state.accessToken)
  const user = useAuthStore((state) => state.user)
  const location = useLocation()
  if (!token) return <Navigate to="/login" replace state={{ from: `${location.pathname}${location.search}` }} />
  if (!user) return <LoadingState label="正在验证管理员身份…" />
  if (user.role !== 'ADMIN') {
    return (
      <Result
        status="403"
        title="这里需要管理员权限"
        subTitle="当前账号可以逛商店，但不能进入运营后台。"
        extra={<Button type="primary" href="/">返回商城</Button>}
      />
    )
  }
  return <Outlet />
}
