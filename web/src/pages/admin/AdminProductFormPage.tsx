import { useEffect } from 'react'
import { Button, Form, Input, InputNumber, Select, Switch, message } from 'antd'
import { ArrowLeftOutlined } from '@ant-design/icons'
import { useNavigate, useParams } from 'react-router'
import { useAdminProduct, useProductMutation } from '../../api/hooks'
import { getErrorMessage } from '../../lib/api'
import { centsToInput, inputToCents } from '../../lib/money'
import type { ProductInput, ProductStatus } from '../../types'
import { ErrorState, LoadingState } from '../../components/ui/AsyncState'
import { PageHeader } from '../../components/ui/PageHeader'

interface ProductFormValues extends Omit<ProductInput, 'priceCents' | 'compareAtPriceCents' | 'galleryUrls'> {
  priceCents: string
  compareAtPriceCents: string
  galleryUrls: string
}

const defaults: ProductFormValues = {
  sku: '', name: '', slug: '', subtitle: '', description: '', story: '', style: '', origin: '', abv: 5,
  ibu: 20, volumeMl: 330, priceCents: '29.00', compareAtPriceCents: '0', stock: 0, imageUrl: '', galleryUrls: '',
  featured: false, status: 'DRAFT', rating: 0,
}

export default function AdminProductFormPage() {
  const { id } = useParams(); const editing = Boolean(id); const productQuery = useAdminProduct(id || '')
  const [form] = Form.useForm<ProductFormValues>(); const mutations = useProductMutation(); const navigate = useNavigate(); const [messageApi, contextHolder] = message.useMessage()
  useEffect(() => {
    const product = productQuery.data
    if (editing && product) form.setFieldsValue({ ...product, priceCents: centsToInput(product.priceCents), compareAtPriceCents: centsToInput(product.compareAtPriceCents), galleryUrls: product.galleryUrls.join('\n') })
  }, [editing, form, productQuery.data])
  const submit = async (values: ProductFormValues) => {
    try {
      const data: ProductInput = { ...values, slug: values.slug.trim(), sku: values.sku.trim().toUpperCase(), priceCents: inputToCents(values.priceCents), compareAtPriceCents: inputToCents(values.compareAtPriceCents || '0'), galleryUrls: values.galleryUrls.split(/[\n,]/).map((url) => url.trim()).filter(Boolean), imageUrl: values.imageUrl.trim() }
      if (editing) await mutations.update.mutateAsync({ id: Number(id), data })
      else await mutations.create.mutateAsync(data)
      messageApi.success(editing ? '商品信息已更新' : '新商品已创建'); navigate('/admin/products')
    } catch (error) { messageApi.error(getErrorMessage(error, '请检查表单后重试')) }
  }
  if (editing && productQuery.isLoading) return <LoadingState label="正在读取商品档案…" />
  if (editing && (productQuery.isError || !productQuery.data)) return <ErrorState error={productQuery.error} onRetry={() => void productQuery.refetch()} />
  return <>{contextHolder}<Button type="link" icon={<ArrowLeftOutlined />} href="/admin/products">返回商品列表</Button><PageHeader eyebrow="PRODUCT EDITOR" title={editing ? '编辑商品' : '创建商品'} description="完整记录风味参数、售价和库存。带 * 的字段必须填写。" />
    <Form<ProductFormValues> form={form} layout="vertical" initialValues={defaults} onFinish={submit} className="product-editor" requiredMark="optional">
      <div className="product-editor__grid"><div><section className="admin-panel"><h2>基本信息</h2><div className="form-grid form-grid--two"><Form.Item name="name" label="商品名称" rules={[{ required: true, message: '请输入商品名称' }]}><Input placeholder="例如：柚见夏天 社交IPA" /></Form.Item><Form.Item name="sku" label="SKU" rules={[{ required: true, message: '请输入 SKU' }, { pattern: /^[A-Za-z0-9_-]+$/, message: '仅支持字母、数字、横线与下划线' }]}><Input placeholder="MALT-IPA-001" /></Form.Item><Form.Item name="slug" label="URL 标识" rules={[{ required: true, message: '请输入 URL 标识' }, { pattern: /^[a-z0-9-]+$/, message: '使用小写字母、数字与横线' }]}><Input placeholder="citrus-session-ipa" /></Form.Item><Form.Item name="style" label="啤酒风格" rules={[{ required: true, message: '请输入啤酒风格' }]}><Input placeholder="社交 IPA" /></Form.Item></div><Form.Item name="subtitle" label="一句话副标题" rules={[{ required: true, message: '请输入副标题' }]}><Input placeholder="用简短的一句话描述它" /></Form.Item><Form.Item name="description" label="商品描述" rules={[{ required: true, message: '请输入商品描述' }]}><Input.TextArea rows={4} showCount maxLength={1000} /></Form.Item><Form.Item name="story" label="风味故事" rules={[{ required: true, message: '请输入风味故事' }]}><Input.TextArea rows={5} showCount maxLength={2000} /></Form.Item></section>
        <section className="admin-panel"><h2>图片与产地</h2><Form.Item name="origin" label="产地" rules={[{ required: true, message: '请输入产地' }]}><Input placeholder="中国 · 上海" /></Form.Item><Form.Item name="imageUrl" label="主图 URL" rules={[{ required: true, message: '请输入主图 URL' }, { type: 'url', message: '请输入完整图片 URL' }]}><Input placeholder="https://…" /></Form.Item><Form.Item name="galleryUrls" label="图库 URL" extra="每行一个地址，也可以使用英文逗号分隔" rules={[{ validator: (_, value: string) => !value || value.split(/[\n,]/).every((url) => { try { new URL(url.trim()); return true } catch { return false } }) ? Promise.resolve() : Promise.reject(new Error('每个图库地址都应是完整 URL')) }]}><Input.TextArea rows={4} placeholder="https://…" /></Form.Item></section></div>
        <aside><section className="admin-panel"><h2>销售设置</h2><Form.Item name="status" label="商品状态" rules={[{ required: true }]}><Select options={[{ value: 'DRAFT', label: '草稿' }, { value: 'ACTIVE', label: '在售' }, { value: 'ARCHIVED', label: '归档' }] as { value: ProductStatus; label: string }[]} /></Form.Item><Form.Item name="featured" label="设为酿酒师精选" valuePropName="checked"><Switch /></Form.Item><div className="form-grid form-grid--two"><Form.Item name="priceCents" label="售价（元）" rules={[{ required: true, message: '请输入售价' }, { pattern: /^\d+(\.\d{1,2})?$/, message: '最多两位小数' }]}><Input prefix="¥" inputMode="decimal" /></Form.Item><Form.Item name="compareAtPriceCents" label="划线价（元）" rules={[{ required: true, message: '无划线价请填 0' }, { pattern: /^\d+(\.\d{1,2})?$/, message: '最多两位小数' }]}><Input prefix="¥" inputMode="decimal" /></Form.Item><Form.Item name="stock" label="库存" rules={[{ required: true, message: '请输入库存' }]}><InputNumber min={0} max={999999} precision={0} className="full-width" /></Form.Item><Form.Item name="rating" label="评分"><InputNumber min={0} max={5} step={0.1} precision={1} className="full-width" /></Form.Item></div></section>
        <section className="admin-panel"><h2>风味参数</h2><Form.Item name="abv" label="酒精度（% ABV）" rules={[{ required: true }]}><InputNumber min={0} max={100} step={0.1} className="full-width" /></Form.Item><Form.Item name="ibu" label="苦度（IBU）" rules={[{ required: true }]}><InputNumber min={0} max={200} precision={0} className="full-width" /></Form.Item><Form.Item name="volumeMl" label="容量（ml）" rules={[{ required: true }]}><InputNumber min={1} max={100000} precision={0} className="full-width" /></Form.Item></section><div className="editor-actions"><Button size="large" href="/admin/products">取消</Button><Button type="primary" size="large" htmlType="submit" loading={mutations.create.isPending || mutations.update.isPending}>{editing ? '保存修改' : '创建商品'}</Button></div></aside></div>
    </Form></>
}
