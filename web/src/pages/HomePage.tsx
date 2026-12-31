import { Button, Skeleton } from 'antd'
import { ArrowRightOutlined, CompassOutlined, SafetyCertificateOutlined, SoundOutlined } from '@ant-design/icons'
import { Link } from 'react-router'
import { useProducts, useProductStyles } from '../api/hooks'
import { ProductCard } from '../components/products/ProductCard'
import { EmptyState, ErrorState } from '../components/ui/AsyncState'

export default function HomePage() {
  const featured = useProducts({ page: 1, pageSize: 4, featured: true, sort: 'featured' })
  const styles = useProductStyles()
  return (
    <>
      <section className="hero">
        <div className="hero__shade" />
        <div className="page-width hero__content">
          <div className="hero__copy">
            <span className="eyebrow eyebrow--light">独立风味 · 认真挑选</span>
            <h1>把平凡日子，<br /><em>酿成值得记住的一杯。</em></h1>
            <p>从柑橘明亮的 IPA 到烘焙深邃的世涛，我们找到有个性的中国精酿，也把每一瓶背后的故事讲给你听。</p>
            <div className="hero__actions">
              <Button type="primary" size="large" href="/products">探索本季风味 <ArrowRightOutlined /></Button>
              <Button ghost size="large" href="#featured">看看酿酒师精选</Button>
            </div>
          </div>
          <div className="hero__tasting-card" aria-label="本周品饮主题">
            <span>ISSUE Nº 01</span>
            <strong>本周品饮主题</strong>
            <h2>酒花、麦芽<br />和一点时间</h2>
            <p>不必急着定义风味。<br />先闻香，再小酌，让感受慢慢发生。</p>
            <i>MALT TASTING NOTES</i>
          </div>
        </div>
        <div className="hero__footnote page-width"><span>SCROLL TO EXPLORE</span><span>上海 · 中国</span></div>
      </section>

      <section className="value-strip" aria-label="商店服务承诺">
        <div className="page-width value-strip__inner">
          <div><CompassOutlined /><span><strong>独立选品</strong><small>风味优先，不追逐噱头</small></span></div>
          <div><SafetyCertificateOutlined /><span><strong>妥善交付</strong><small>细致包装，全程可追踪</small></span></div>
          <div><SoundOutlined /><span><strong>真实表达</strong><small>产地、参数与故事清晰呈现</small></span></div>
        </div>
      </section>

      <section id="featured" className="section page-width">
        <header className="section-heading">
          <div><span className="eyebrow">CURATED BY MALT</span><h2>最近，值得喝的几款</h2></div>
          <Link to="/products">查看全部精酿 <ArrowRightOutlined /></Link>
        </header>
        {featured.isLoading ? (
          <div className="product-grid">{[1, 2, 3, 4].map((item) => <Skeleton active key={item} className="product-skeleton" />)}</div>
        ) : featured.isError ? <ErrorState error={featured.error} onRetry={() => void featured.refetch()} />
          : featured.data?.items.length ? <div className="product-grid">{featured.data.items.map((product) => <ProductCard key={product.id} product={product} />)}</div>
            : <EmptyState title="精选酒款正在准备" description="先去全部商品里逛逛，也许会发现新的喜欢。" action={<Button href="/products">浏览全部</Button>} />}
      </section>

      <section className="style-section">
        <div className="page-width style-section__inner">
          <div className="style-section__intro"><span className="eyebrow eyebrow--light">FIND YOUR FLAVOUR</span><h2>今天，想喝哪一种？</h2><p>不需要懂所有术语。从你熟悉的香气和口感出发，就是很好的开始。</p></div>
          <div className="style-links">
            {styles.data?.styles.map((style, index) => (
              <Link key={style} to={`/products?style=${encodeURIComponent(style)}`}><span>0{index + 1}</span><strong>{style}</strong><ArrowRightOutlined /></Link>
            ))}
            {styles.isLoading && <p>正在整理风味分类…</p>}
            {!styles.isLoading && !styles.data?.styles.length && <Link to="/products"><strong>探索全部风味</strong><ArrowRightOutlined /></Link>}
          </div>
        </div>
      </section>

      <section className="section page-width editorial-grid">
        <div className="editorial-grid__visual"><span>THE MALT JOURNAL</span><div className="editorial-grid__seal">M<br />·</div></div>
        <div className="editorial-grid__copy"><span className="eyebrow">ABOUT MALT</span><h2>商店不只卖酒，<br />也保存酿造者的表达。</h2><p>麦芽、水、酒花与酵母，原料很简单，组合却有无限可能。我们记录每款酒的风格、酒精度、苦度和产地，让选择不靠猜测。</p><p>也希望你放慢一点：挑一只干净的杯子，留意温度和香气，和朋友分享一瓶没喝过的啤酒。</p><Link className="text-link" to="/products">开始你的风味探索 <ArrowRightOutlined /></Link></div>
      </section>
    </>
  )
}
