import { useEffect, useState } from 'react'
import { Breadcrumb, Button, InputNumber, Rate, Tabs, Tag, message } from 'antd'
import { ArrowLeftOutlined, ShoppingCartOutlined } from '@ant-design/icons'
import { useLocation, useNavigate, useParams } from 'react-router'
import { useAddCartItem, useProduct } from '../api/hooks'
import { useAuthStore } from '../store/auth'
import { useUiStore } from '../store/ui'
import { getErrorMessage } from '../lib/api'
import { ErrorState, LoadingState } from '../components/ui/AsyncState'
import { ProductImage } from '../components/ui/ProductImage'
import { Price } from '../components/ui/Price'

export default function ProductDetailPage() {
  const { id = '' } = useParams()
  const productQuery = useProduct(id)
  const product = productQuery.data
  const [quantity, setQuantity] = useState(1)
  const [image, setImage] = useState('')
  const token = useAuthStore((state) => state.accessToken)
  const setCartOpen = useUiStore((state) => state.setCartOpen)
  const addItem = useAddCartItem()
  const navigate = useNavigate()
  const location = useLocation()
  const [messageApi, contextHolder] = message.useMessage()
  useEffect(() => { setQuantity(1); setImage('') }, [id])

  if (productQuery.isLoading) return <LoadingState label="正在打开这瓶酒的风味档案…" />
  if (productQuery.isError || !product) return <ErrorState error={productQuery.error || new Error('商品不存在或已下架')} onRetry={() => void productQuery.refetch()} />
  const gallery = [product.imageUrl, ...product.galleryUrls.filter((url) => url !== product.imageUrl)]
  const currentImage = image || gallery[0]
  const addToCart = async () => {
    if (!token) { navigate('/login', { state: { from: location.pathname } }); return }
    try {
      await addItem.mutateAsync({ productId: product.id, quantity })
      messageApi.success('已加入购物车')
      setCartOpen(true)
    } catch (error) { messageApi.error(getErrorMessage(error)) }
  }
  return (
    <div className="page-width page-section product-detail">
      {contextHolder}
      <Breadcrumb items={[{ title: <a href="/">首页</a> }, { title: <a href="/products">全部精酿</a> }, { title: product.name }]} />
      <div className="product-detail__grid">
        <section className="product-gallery" aria-label="商品图片">
          <div className="product-gallery__main"><ProductImage src={currentImage} alt={`${product.name}商品图`} eager /></div>
          {gallery.length > 1 && <div className="product-gallery__thumbs">{gallery.map((url, index) => <button type="button" key={url} className={url === currentImage ? 'active' : ''} onClick={() => setImage(url)} aria-label={`查看第 ${index + 1} 张商品图`}><ProductImage src={url} alt="" /></button>)}</div>}
        </section>
        <section className="product-detail__info">
          <div className="product-detail__labels">{product.featured && <Tag color="gold">酿酒师精选</Tag>}<span>{product.style}</span><span>·</span><span>{product.origin}</span></div>
          <h1>{product.name}</h1><p className="product-detail__subtitle">{product.subtitle}</p>
          <div className="product-detail__rating"><Rate disabled allowHalf value={product.rating} /><span>{product.rating.toFixed(1)} / 5</span></div>
          <Price cents={product.priceCents} compareAt={product.compareAtPriceCents} large />
          <p className="product-detail__description">{product.description}</p>
          <dl className="beer-specs"><div><dt>酒精度</dt><dd>{product.abv}% ABV</dd></div><div><dt>苦度</dt><dd>{product.ibu} IBU</dd></div><div><dt>容量</dt><dd>{product.volumeMl} ml</dd></div></dl>
          <div className="product-detail__stock">{product.stock > 0 ? <><span className="stock-dot" />现货 · {product.stock < 10 ? `仅剩 ${product.stock} 件` : '现在下单，尽快为你发出'}</> : '暂时售罄'}</div>
          <div className="product-detail__purchase">
            <div><label htmlFor="product-quantity">数量</label><InputNumber id="product-quantity" min={1} max={Math.min(99, Math.max(1, product.stock))} value={quantity} onChange={(value) => setQuantity(value || 1)} /></div>
            <Button type="primary" size="large" icon={<ShoppingCartOutlined />} disabled={!product.stock} loading={addItem.isPending} onClick={addToCart}>加入购物车</Button>
          </div>
          <p className="product-detail__shipping">全场实付满 ¥199 免运费 · 不满 ¥199 运费 ¥12</p>
        </section>
      </div>
      <Tabs className="product-story" items={[
        { key: 'story', label: '风味与故事', children: <article className="story-copy"><span className="eyebrow">BEHIND THE BOTTLE</span><h2>关于这一杯</h2><p>{product.story}</p><p>{product.description}</p></article> },
        { key: 'delivery', label: '配送与品饮', children: <div className="story-copy"><h2>让好风味完整抵达</h2><p>我们会仔细包装每一瓶啤酒。收到后请检查包装，并依据酒款风格冷藏或阴凉保存。</p><p>未满 18 岁请勿饮酒。孕妇不宜饮酒，饮酒后请勿驾驶。</p></div> },
      ]} />
      <Button type="link" icon={<ArrowLeftOutlined />} href="/products">继续挑选</Button>
    </div>
  )
}
