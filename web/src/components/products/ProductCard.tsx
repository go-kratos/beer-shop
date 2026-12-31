import { Button, message, Rate, Tag } from 'antd'
import { ShoppingCartOutlined } from '@ant-design/icons'
import { Link, useLocation, useNavigate } from 'react-router'
import type { Product } from '../../types'
import { useAddCartItem } from '../../api/hooks'
import { useAuthStore } from '../../store/auth'
import { useUiStore } from '../../store/ui'
import { getErrorMessage } from '../../lib/api'
import { Price } from '../ui/Price'
import { ProductImage } from '../ui/ProductImage'

export function ProductCard({ product }: { product: Product }) {
  const token = useAuthStore((state) => state.accessToken)
  const setCartOpen = useUiStore((state) => state.setCartOpen)
  const addItem = useAddCartItem()
  const navigate = useNavigate()
  const location = useLocation()
  const [messageApi, contextHolder] = message.useMessage()

  const addToCart = async () => {
    if (!token) {
      messageApi.info('登录后即可把喜欢的啤酒加入购物车')
      navigate('/login', { state: { from: `${location.pathname}${location.search}` } })
      return
    }
    try {
      await addItem.mutateAsync({ productId: product.id, quantity: 1 })
      messageApi.success(`已加入 ${product.name}`)
      setCartOpen(true)
    } catch (error) {
      messageApi.error(getErrorMessage(error))
    }
  }

  return (
    <article className="product-card">
      {contextHolder}
      <Link className="product-card__image" to={`/products/${product.id}`} aria-label={`查看${product.name}详情`}>
        <ProductImage src={product.imageUrl} alt={product.name} />
        {product.featured && <span className="product-card__badge">酿酒师精选</span>}
      </Link>
      <div className="product-card__body">
        <div className="product-card__meta"><span>{product.style}</span><span>{product.origin}</span></div>
        <Link to={`/products/${product.id}`}><h2>{product.name}</h2></Link>
        <p className="product-card__subtitle">{product.subtitle}</p>
        <div className="product-card__rating">
          <Rate disabled allowHalf value={product.rating} />
          <span>{product.rating.toFixed(1)}</span>
        </div>
        <div className="product-card__footer">
          <Price cents={product.priceCents} compareAt={product.compareAtPriceCents} />
          <Button
            type="primary"
            shape="circle"
            icon={<ShoppingCartOutlined />}
            aria-label={`将${product.name}加入购物车`}
            disabled={product.stock === 0 || addItem.isPending}
            onClick={addToCart}
          />
        </div>
        {product.stock === 0 ? <Tag color="default">暂时售罄</Tag> : product.stock < 10 ? <Tag color="orange">仅剩 {product.stock} 件</Tag> : null}
      </div>
    </article>
  )
}
