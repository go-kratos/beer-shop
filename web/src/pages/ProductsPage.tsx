import { Button, Form, Input, Pagination, Select, Skeleton } from 'antd'
import { FilterOutlined, SearchOutlined } from '@ant-design/icons'
import { useSearchParams } from 'react-router'
import { useEffect } from 'react'
import { useProducts, useProductStyles } from '../api/hooks'
import { ProductCard } from '../components/products/ProductCard'
import { EmptyState, ErrorState } from '../components/ui/AsyncState'
import { PageHeader } from '../components/ui/PageHeader'

export default function ProductsPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const [form] = Form.useForm<{ search: string }>()
  const styles = useProductStyles()
  const page = Math.max(1, Number(searchParams.get('page')) || 1)
  const search = searchParams.get('search') || ''
  const style = searchParams.get('style') || undefined
  const requestedSort = searchParams.get('sort') || 'featured'
  const sort = (['featured', 'newest', 'price_asc', 'price_desc', 'rating'].includes(requestedSort) ? requestedSort : 'featured') as 'featured' | 'newest' | 'price_asc' | 'price_desc' | 'rating'
  const featured = searchParams.get('featured') === 'true' || undefined
  const products = useProducts({ page, pageSize: 12, search: search || undefined, style, sort, featured })
  useEffect(() => { form.setFieldValue('search', search) }, [form, search])

  const updateParams = (changes: Record<string, string | undefined>) => {
    const next = new URLSearchParams(searchParams)
    Object.entries(changes).forEach(([key, value]) => value ? next.set(key, value) : next.delete(key))
    if (!('page' in changes)) next.delete('page')
    setSearchParams(next)
  }

  return (
    <div className="page-width page-section">
      <PageHeader eyebrow="THE BOTTLE SHOP" title={featured ? '酿酒师精选' : '找到你的下一杯'} description="按风格、香气与心情挑选。每一款参数，都来自真实商品数据。" />
      <section className="catalog-filters" aria-label="商品筛选">
        <Form form={form} initialValues={{ search }} onFinish={({ search: value }) => updateParams({ search: value?.trim() })} className="catalog-search">
          <Form.Item name="search" noStyle><Input allowClear size="large" prefix={<SearchOutlined />} placeholder="搜索酒名、风味或产地" aria-label="搜索商品" /></Form.Item>
          <Button type="primary" htmlType="submit">搜索</Button>
        </Form>
        <div className="catalog-filters__selects">
          <Select value={style || ''} onChange={(value) => updateParams({ style: value || undefined })} aria-label="按啤酒风格筛选" options={[{ value: '', label: '全部风格' }, ...(styles.data?.styles || []).map((item) => ({ value: item, label: item }))]} />
          <Select value={sort} onChange={(value) => updateParams({ sort: value })} aria-label="商品排序方式" options={[
            { value: 'featured', label: '推荐优先' }, { value: 'newest', label: '最新上架' },
            { value: 'price_asc', label: '价格从低到高' }, { value: 'price_desc', label: '价格从高到低' },
            { value: 'rating', label: '好评优先' },
          ]} />
          <Button icon={<FilterOutlined />} className={featured ? 'is-active' : ''} onClick={() => updateParams({ featured: featured ? undefined : 'true' })}>只看精选</Button>
        </div>
      </section>
      <div className="catalog-result-bar" aria-live="polite"><span>{products.data ? `共 ${products.data.total} 款精酿` : '正在整理酒架…'}</span>{(search || style || featured) && <Button type="link" onClick={() => { form.resetFields(); setSearchParams({}) }}>清除筛选</Button>}</div>
      {products.isLoading ? <div className="product-grid">{Array.from({ length: 8 }, (_, index) => <Skeleton active key={index} className="product-skeleton" />)}</div>
        : products.isError ? <ErrorState error={products.error} onRetry={() => void products.refetch()} />
          : products.data?.items.length ? <div className="product-grid">{products.data.items.map((product) => <ProductCard key={product.id} product={product} />)}</div>
            : <EmptyState title="没有找到合适的酒款" description="试试减少筛选条件，或者搜索其他风格与产地。" action={<Button type="primary" onClick={() => { form.resetFields(); setSearchParams({}) }}>查看全部商品</Button>} />}
      {products.data && products.data.total > 12 && <Pagination className="catalog-pagination" current={page} pageSize={12} total={products.data.total} showSizeChanger={false} onChange={(nextPage) => { updateParams({ page: String(nextPage) }); window.scrollTo({ top: 0, behavior: 'smooth' }) }} />}
    </div>
  )
}
