import { Button, InputNumber, Popconfirm } from 'antd'
import { DeleteOutlined, ShoppingOutlined } from '@ant-design/icons'
import { Link } from 'react-router'
import { useCart, useClearCart, useRemoveCartItem, useUpdateCartItem } from '../../api/hooks'
import { getErrorMessage } from '../../lib/api'
import { EmptyState, ErrorState, LoadingState } from '../ui/AsyncState'
import { ProductImage } from '../ui/ProductImage'
import { OrderSummary } from '../orders/OrderSummary'
import { message } from 'antd'
import { formatMoney } from '../../lib/money'

export function CartContent({ compact = false, onCheckout }: { compact?: boolean; onCheckout?: () => void }) {
  const cartQuery = useCart()
  const updateItem = useUpdateCartItem()
  const removeItem = useRemoveCartItem()
  const clearCart = useClearCart()
  const [messageApi, contextHolder] = message.useMessage()

  if (cartQuery.isLoading) return <LoadingState label="正在打开你的购物车…" />
  if (cartQuery.isError) return <ErrorState error={cartQuery.error} onRetry={() => void cartQuery.refetch()} />
  const cart = cartQuery.data
  if (!cart || cart.items.length === 0) {
    return <EmptyState title="购物车还空着" description="从一款感兴趣的精酿开始，慢慢装满它。" action={<Button type="primary" href="/products" icon={<ShoppingOutlined />}>去选啤酒</Button>} />
  }

  const run = async (action: () => Promise<unknown>, success: string) => {
    try {
      await action()
      if (success) messageApi.success(success)
    } catch (error) {
      messageApi.error(getErrorMessage(error))
    }
  }

  return (
    <div className={compact ? 'cart-content cart-content--compact' : 'cart-content'}>
      {contextHolder}
      <div className="cart-content__items">
        {cart.items.map((item) => (
          <article className="cart-line" key={item.productId}>
            <Link to={`/products/${item.productId}`} className="cart-line__image">
              <ProductImage src={item.product.imageUrl} alt={item.product.name} />
            </Link>
            <div className="cart-line__info">
              <Link to={`/products/${item.productId}`}><h3>{item.product.name}</h3></Link>
              <p>{item.product.volumeMl} ml · {item.product.style}</p>
              <strong>{formatMoney(item.lineTotalCents)}</strong>
            </div>
            <div className="cart-line__controls">
              <label className="sr-only" htmlFor={`cart-quantity-${item.productId}`}>{item.product.name}数量</label>
              <InputNumber
                id={`cart-quantity-${item.productId}`}
                min={0}
                max={Math.min(99, item.product.stock)}
                value={item.quantity}
                disabled={updateItem.isPending}
                onChange={(quantity) => {
                  if (quantity !== null && quantity !== item.quantity) {
                    void run(() => updateItem.mutateAsync({ productId: item.productId, quantity }), '')
                  }
                }}
              />
              <Button
                type="text"
                danger
                icon={<DeleteOutlined />}
                aria-label={`删除${item.product.name}`}
                disabled={removeItem.isPending}
                onClick={() => void run(() => removeItem.mutateAsync(item.productId), '已移除商品')}
              />
            </div>
          </article>
        ))}
      </div>
      <OrderSummary data={cart} />
      <div className="cart-content__actions">
        <Button type="primary" size="large" block href="/checkout" onClick={onCheckout}>去结算</Button>
        {!compact && (
          <Popconfirm title="清空整个购物车？" okText="确认清空" cancelText="保留商品" onConfirm={() => void run(() => clearCart.mutateAsync(), '购物车已清空')}>
            <Button danger disabled={clearCart.isPending}>清空购物车</Button>
          </Popconfirm>
        )}
        {compact && <Button block href="/cart" onClick={onCheckout}>查看完整购物车</Button>}
      </div>
    </div>
  )
}
