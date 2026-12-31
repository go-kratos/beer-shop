import { Button, Form, Input, message } from 'antd'
import { LockOutlined, MailOutlined } from '@ant-design/icons'
import { Link, useLocation, useNavigate } from 'react-router'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { authApi } from '../api'
import { getErrorMessage } from '../lib/api'
import { useAuthStore } from '../store/auth'

export default function LoginPage() {
  const setAuth = useAuthStore((state) => state.setAuth)
  const navigate = useNavigate()
  const location = useLocation()
  const queryClient = useQueryClient()
  const [messageApi, contextHolder] = message.useMessage()
  const login = useMutation({ mutationFn: authApi.login })
  const from = (location.state as { from?: string } | null)?.from
  const submit = async (values: { email: string; password: string }) => {
    try {
      const result = await login.mutateAsync({ ...values, email: values.email.trim() })
      queryClient.clear()
      setAuth(result.accessToken, result.user)
      messageApi.success(`欢迎回来，${result.user.name}`)
      navigate(from?.startsWith('/') ? from : result.user.role === 'ADMIN' ? '/admin' : '/', { replace: true })
    } catch (error) { messageApi.error(getErrorMessage(error, '邮箱或密码不正确')) }
  }
  return (
    <div className="auth-page page-width">
      {contextHolder}<div className="auth-page__intro"><span className="eyebrow">WELCOME BACK</span><h1>回来继续，<br />你的风味探索。</h1><p>登录后管理购物车、收货地址和每一次品饮记录。</p><div className="auth-page__quote">“好啤酒值得等待，<br />但不必等待太久。”</div></div>
      <section className="auth-card" aria-labelledby="login-title"><span className="eyebrow">ACCOUNT</span><h2 id="login-title">登录 MALT</h2><p>还没有账号？<Link to="/register" state={location.state}>免费注册</Link></p>
        <Form layout="vertical" onFinish={submit} requiredMark={false} size="large">
          <Form.Item name="email" label="邮箱地址" rules={[{ required: true, message: '请输入邮箱地址' }, { type: 'email', message: '请输入有效的邮箱地址' }]}><Input prefix={<MailOutlined />} autoComplete="email" placeholder="you@example.com" /></Form.Item>
          <Form.Item name="password" label="密码" rules={[{ required: true, message: '请输入密码' }]}><Input.Password prefix={<LockOutlined />} autoComplete="current-password" placeholder="输入你的密码" /></Form.Item>
          <Button type="primary" htmlType="submit" block loading={login.isPending}>登录</Button>
        </Form>
        <div className="demo-credentials"><strong>体验账号</strong><p>顾客：demo@beer.shop / Demo123!</p><p>管理员：admin@beer.shop / Admin123!</p></div>
      </section>
    </div>
  )
}
