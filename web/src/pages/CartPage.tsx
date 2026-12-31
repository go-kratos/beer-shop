import { CartContent } from '../components/cart/CartContent'
import { PageHeader } from '../components/ui/PageHeader'

export default function CartPage() {
  return <div className="page-width page-section narrow-section"><PageHeader eyebrow="YOUR SELECTION" title="购物车" description="调整数量或移除酒款，金额会由服务端实时重新计算。" /><CartContent /></div>
}
