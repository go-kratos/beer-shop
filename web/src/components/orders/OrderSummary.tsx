import { Divider } from 'antd'
import type { Cart, Order } from '../../types'
import { formatMoney } from '../../lib/money'

export function OrderSummary({ data, title = '金额明细' }: { data: Cart | Order; title?: string }) {
  return (
    <section className="money-summary" aria-label={title}>
      <h2>{title}</h2>
      <dl>
        <div><dt>商品小计</dt><dd>{formatMoney(data.subtotalCents)}</dd></div>
        <div><dt>运费</dt><dd>{data.shippingCents === 0 ? '免运费' : formatMoney(data.shippingCents)}</dd></div>
        <div className="money-summary__discount"><dt>优惠</dt><dd>−{formatMoney(data.discountCents)}</dd></div>
      </dl>
      <Divider />
      <div className="money-summary__total"><span>合计</span><strong>{formatMoney(data.totalCents)}</strong></div>
    </section>
  )
}
