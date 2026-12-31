import { Button, Form, Input, message } from 'antd'
import { LockOutlined, MailOutlined, UserOutlined } from '@ant-design/icons'
import { Link, useLocation, useNavigate } from 'react-router'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { authApi } from '../api'
import { getErrorMessage } from '../lib/api'
import { useAuthStore } from '../store/auth'

interface RegisterForm { name: string; email: string; password: string; confirm: string }

export default function RegisterPage() {
  const setAuth = useAuthStore((state) => state.setAuth)
  const navigate = useNavigate(); const location = useLocation(); const queryClient = useQueryClient()
  const [messageApi, contextHolder] = message.useMessage()
  const register = useMutation({ mutationFn: authApi.register })
  const from = (location.state as { from?: string } | null)?.from
  const submit = async (values: RegisterForm) => {
    try {
      const result = await register.mutateAsync({ name: values.name.trim(), email: values.email.trim(), password: values.password })
      queryClient.clear(); setAuth(result.accessToken, result.user); messageApi.success('账号已创建，欢迎加入 MALT')
      navigate(from?.startsWith('/') ? from : '/', { replace: true })
    } catch (error) { messageApi.error(getErrorMessage(error)) }
  }
  return (
    <div className="auth-page page-width">{contextHolder}<div className="auth-page__intro"><span className="eyebrow">JOIN THE TABLE</span><h1>为下一次发现，<br />留一个位置。</h1><p>创建账号，把喜欢的酒款、地址与订单妥帖收好。</p><div className="auth-page__quote">第一单满 ¥99 可使用<br /><strong>WELCOME10</strong> 优惠码。</div></div>
      <section className="auth-card" aria-labelledby="register-title"><span className="eyebrow">NEW ACCOUNT</span><h2 id="register-title">注册账号</h2><p>已经有账号？<Link to="/login" state={location.state}>直接登录</Link></p>
        <Form layout="vertical" onFinish={submit} requiredMark={false} size="large">
          <Form.Item name="name" label="你的称呼" rules={[{ required: true, message: '请输入称呼' }, { max: 40, message: '称呼不能超过 40 个字符' }]}><Input prefix={<UserOutlined />} autoComplete="name" placeholder="怎么称呼你" /></Form.Item>
          <Form.Item name="email" label="邮箱地址" rules={[{ required: true, message: '请输入邮箱地址' }, { type: 'email', message: '请输入有效的邮箱地址' }]}><Input prefix={<MailOutlined />} autoComplete="email" placeholder="you@example.com" /></Form.Item>
          <Form.Item name="password" label="设置密码" extra="8–72 字节，建议组合字母、数字与符号" rules={[{ required: true, message: '请设置密码' }, { validator: (_, value: string) => { const bytes = new TextEncoder().encode(value || '').length; return bytes >= 8 && bytes <= 72 ? Promise.resolve() : Promise.reject(new Error('密码长度须为 8–72 字节（中文通常占 3 字节）')) } }]}><Input.Password prefix={<LockOutlined />} autoComplete="new-password" placeholder="至少 8 个字节" /></Form.Item>
          <Form.Item name="confirm" label="确认密码" dependencies={['password']} rules={[{ required: true, message: '请再次输入密码' }, ({ getFieldValue }) => ({ validator: (_, value) => value === getFieldValue('password') ? Promise.resolve() : Promise.reject(new Error('两次输入的密码不一致')) })]}><Input.Password prefix={<LockOutlined />} autoComplete="new-password" placeholder="再次输入密码" /></Form.Item>
          <Button type="primary" htmlType="submit" block loading={register.isPending}>创建账号</Button>
        </Form>
      </section>
    </div>
  )
}
