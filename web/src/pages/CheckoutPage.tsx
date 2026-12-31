import { useEffect, useState } from 'react'
import { Button, Form, Input, Radio, Tag, message } from 'antd'
import { CreditCardOutlined, HomeOutlined, PlusOutlined } from '@ant-design/icons'
import { useNavigate } from 'react-router'
import { useAddresses, useCart, useCheckout } from '../api/hooks'
import { getErrorMessage } from '../lib/api'
import { formatMoney } from '../lib/money'
import { AddressFormModal } from '../components/addresses/AddressFormModal'
import { EmptyState, ErrorState, LoadingState } from '../components/ui/AsyncState'
import { PageHeader } from '../components/ui/PageHeader'
import { OrderSummary } from '../components/orders/OrderSummary'
import { ProductImage } from '../components/ui/ProductImage'

interface CheckoutForm { paymentMethod: 'MOCK' | 'CASH_ON_DELIVERY'; couponCode?: string; remark?: string }

export default function CheckoutPage() {
  const cartQuery = useCart(); const addressesQuery = useAddresses(); const checkout = useCheckout()
  const [addressId, setAddressId] = useState<number>(); const [addressOpen, setAddressOpen] = useState(false)
  const [messageApi, contextHolder] = message.useMessage(); const navigate = useNavigate()
  useEffect(() => {
    if (!addressId && addressesQuery.data?.items.length) {
      setAddressId((addressesQuery.data.items.find((item) => item.isDefault) || addressesQuery.data.items[0]).id)
    }
  }, [addressId, addressesQuery.data])
  const submit = async (values: CheckoutForm) => {
    if (!addressId) { messageApi.warning('请先选择或新增收货地址'); return }
    try {
      const result = await checkout.mutateAsync({ addressId, paymentMethod: values.paymentMethod, couponCode: values.couponCode?.trim().toUpperCase() || undefined, remark: values.remark?.trim() || undefined })
      messageApi.success('订单已创建')
      navigate(`/checkout/result/${result.order.id}`, { replace: true })
    } catch (error) { messageApi.error(getErrorMessage(error)) }
  }
  if (cartQuery.isLoading || addressesQuery.isLoading) return <LoadingState label="正在核对商品与配送信息…" />
  if (cartQuery.isError || addressesQuery.isError) return <ErrorState error={cartQuery.error || addressesQuery.error} onRetry={() => { void cartQuery.refetch(); void addressesQuery.refetch() }} />
  if (!cartQuery.data?.items.length) return <div className="page-width page-section"><EmptyState title="暂时没有可结算的商品" description="先挑选几瓶喜欢的精酿，再回来完成订单。" action={<Button type="primary" href="/products">去选啤酒</Button>} /></div>
  const cart = cartQuery.data
  return (
    <div className="page-width page-section checkout-page">{contextHolder}
      <PageHeader eyebrow="SECURE CHECKOUT" title="确认订单" description="库存、优惠与最终金额均由服务端校验。模拟支付不会收集任何银行卡信息。" />
      <Form<CheckoutForm> layout="vertical" onFinish={submit} initialValues={{ paymentMethod: 'MOCK', couponCode: '', remark: '' }}>
        <div className="checkout-grid"><div className="checkout-main">
          <section className="checkout-section"><div className="checkout-section__heading"><h2><HomeOutlined /> 收货地址</h2><Button type="text" icon={<PlusOutlined />} onClick={() => setAddressOpen(true)}>新增地址</Button></div>
            {addressesQuery.data?.items.length ? <Radio.Group className="checkout-addresses" value={addressId} onChange={(event) => setAddressId(event.target.value as number)}>{addressesQuery.data.items.map((address) => <Radio value={address.id} key={address.id} className="checkout-address"><div><strong>{address.recipient}</strong><span>{address.phone}</span>{address.isDefault && <Tag color="green">默认</Tag>}<p>{address.province} {address.city} {address.detail}</p></div></Radio>)}</Radio.Group> : <div className="inline-empty"><p>请先添加收货地址</p><Button icon={<PlusOutlined />} onClick={() => setAddressOpen(true)}>添加地址</Button></div>}
          </section>
          <section className="checkout-section"><h2><CreditCardOutlined /> 支付方式</h2><Form.Item name="paymentMethod" noStyle><Radio.Group className="payment-options"><Radio value="MOCK"><strong>模拟支付</strong><span>演示环境，下单后在订单页完成 MOCK 支付</span></Radio><Radio value="CASH_ON_DELIVERY"><strong>货到付款</strong><span>订单将直接进入备货，收货时按订单金额付款</span></Radio></Radio.Group></Form.Item></section>
          <section className="checkout-section"><h2>优惠与备注</h2><div className="form-grid form-grid--two"><Form.Item name="couponCode" label="优惠码" extra="WELCOME10：小计满 ¥99 享 9 折，最高减 ¥30"><Input placeholder="输入优惠码（选填）" autoCapitalize="characters" /></Form.Item><Form.Item name="remark" label="订单备注" rules={[{ max: 200, message: '备注不能超过 200 个字符' }]}><Input placeholder="配送时间等需求（选填）" maxLength={200} /></Form.Item></div></section>
        </div><aside className="checkout-aside"><h2>本次选购 <span>{cart.itemCount} 件</span></h2><div className="checkout-items">{cart.items.map((item) => <div key={item.productId}><ProductImage src={item.product.imageUrl} alt="" /><p><strong>{item.product.name}</strong><span>{item.quantity} × {formatMoney(item.product.priceCents)}</span></p><b>{formatMoney(item.lineTotalCents)}</b></div>)}</div><OrderSummary data={cart} /><p className="checkout-aside__note">若使用优惠码，折扣将在提交订单时计算，以订单结果为准。</p><Button type="primary" size="large" block htmlType="submit" loading={checkout.isPending}>提交订单 · {formatMoney(cart.totalCents)}</Button></aside></div>
      </Form>
      <AddressFormModal open={addressOpen} onClose={() => setAddressOpen(false)} />
    </div>
  )
}
