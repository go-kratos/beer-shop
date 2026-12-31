#!/usr/bin/env node
/**
 * Beer Shop 真实 API 冒烟测试。
 * 仅对可丢弃的演示环境运行：脚本会创建用户、地址和订单。
 * 用法：node scripts/smoke.mjs
 * 环境变量：API_BASE_URL、ADMIN_EMAIL、ADMIN_PASSWORD。
 */

const apiBase = (process.env.API_BASE_URL ?? 'http://127.0.0.1:8080/api/v1').replace(/\/$/, '')
const serviceOrigin = apiBase.replace(/\/api\/v1$/, '')
const adminEmail = process.env.ADMIN_EMAIL ?? 'admin@beer.shop'
const adminPassword = process.env.ADMIN_PASSWORD ?? 'Admin123!'
const runId = `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
const customerEmail = `smoke-${runId}@beer.shop`

function assert(condition, message) {
  if (!condition) throw new Error(`断言失败：${message}`)
}

async function request(path, { method = 'GET', token, body, expected = 200 } = {}) {
  const response = await fetch(`${apiBase}${path}`, {
    method,
    headers: {
      Accept: 'application/json',
      ...(body === undefined ? {} : { 'Content-Type': 'application/json' }),
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const text = await response.text()
  let data
  try {
    data = text ? JSON.parse(text) : {}
  } catch {
    throw new Error(`${method} ${path} 返回非 JSON（HTTP ${response.status}）：${text.slice(0, 300)}`)
  }
  if (response.status !== expected) {
    throw new Error(`${method} ${path} 期望 HTTP ${expected}，实际 ${response.status}：${JSON.stringify(data)}`)
  }
  return data
}

async function health(path) {
  const response = await fetch(`${serviceOrigin}${path}`)
  assert(response.ok, `${path} 应返回成功状态，实际为 ${response.status}`)
}

async function main() {
  console.log(`开始验证 ${apiBase}`)
  await health('/healthz')
  await health('/readyz')
  console.log('✓ 存活与就绪检查')

  const adminAuth = await request('/auth/login', {
    method: 'POST',
    body: { email: adminEmail, password: adminPassword },
  })
  assert(adminAuth.user?.role === 'ADMIN', '演示管理员必须具有 ADMIN 角色')
  const adminToken = adminAuth.accessToken

  const customerAuth = await request('/auth/register', {
    method: 'POST',
    body: { email: customerEmail, password: 'Smoke123!', name: '冒烟测试顾客' },
  })
  const customerToken = customerAuth.accessToken
  assert(customerToken, '注册应返回访问令牌')
  const me = await request('/auth/me', { token: customerToken })
  assert(me.user?.email === customerEmail, '当前用户邮箱应与注册邮箱一致')
  await request('/admin/dashboard', { token: customerToken, expected: 403 })
  console.log('✓ 注册、登录态与后台越权防护')

  const catalog = await request('/products?page=1&pageSize=50&sort=featured')
  assert(Array.isArray(catalog.items) && catalog.items.length >= 8, '至少应初始化 8 款商品')
  const product = catalog.items.find((item) => item.status === 'ACTIVE' && item.stock >= 3)
  assert(product, '至少需要一款库存不少于 3 的在售商品')
  const initialStock = product.stock

  let cart = await request('/cart/items', {
    method: 'POST', token: customerToken, body: { productId: product.id, quantity: 1 },
  })
  assert(cart.itemCount === 1, '首次加购后应有一件商品')
  cart = await request(`/cart/items/${product.id}`, {
    method: 'PUT', token: customerToken, body: { quantity: 2 },
  })
  assert(cart.itemCount === 2 && cart.items[0].quantity === 2, '修改数量后应有两件商品')
  assert(cart.subtotalCents === product.priceCents * 2, '购物车小计应由服务端实时价格计算')

  const addressReply = await request('/addresses', {
    method: 'POST',
    token: customerToken,
    body: {
      recipient: '冒烟测试顾客', phone: '13800138000', province: '上海市',
      city: '上海市', detail: `测试路 ${runId} 号`, postalCode: '200000', isDefault: true,
    },
  })
  const address = addressReply.address
  assert(address?.id > 0 && address.isDefault, '首个地址应创建成功并设为默认')

  const checkoutReply = await request('/checkout', {
    method: 'POST',
    token: customerToken,
    body: { addressId: address.id, paymentMethod: 'MOCK', couponCode: 'WELCOME10', remark: '真实 API 冒烟测试' },
  })
  const order = checkoutReply.order
  assert(order?.orderNo && order.items[0].quantity === 2, '订单应包含商品数量快照')
  assert(order.status === 'PENDING_PAYMENT' && order.paymentStatus === 'UNPAID', 'MOCK 订单创建后应待支付')
  const productAfterOrder = await request(`/products/${product.id}`)
  assert(productAfterOrder.product.stock === initialStock - 2, '下单后库存应准确扣减')
  cart = await request('/cart', { token: customerToken })
  assert(cart.itemCount === 0 && cart.items.length === 0, '下单后购物车应清空')

  const paidReply = await request(`/orders/${order.id}/pay`, { method: 'POST', token: customerToken, body: {} })
  assert(paidReply.order.status === 'PAID' && paidReply.order.paymentStatus === 'PAID', '模拟支付后订单应为已支付')
  const customerOrders = await request('/orders?page=1&pageSize=20', { token: customerToken })
  assert(customerOrders.items.some((item) => item.id === order.id), '顾客订单列表应包含新订单')
  console.log('✓ 加购、地址、事务下单、库存扣减与模拟支付')

  const adminOrders = await request(`/admin/orders?page=1&pageSize=20&search=${encodeURIComponent(order.orderNo)}`, { token: adminToken })
  assert(adminOrders.items.some((item) => item.id === order.id), '后台应能检索新订单')
  const processing = await request(`/admin/orders/${order.id}/status`, {
    method: 'PATCH', token: adminToken, body: { status: 'PROCESSING' },
  })
  assert(processing.order.status === 'PROCESSING', '已支付订单应能推进到履约中')
  const shipped = await request(`/admin/orders/${order.id}/status`, {
    method: 'PATCH', token: adminToken, body: { status: 'SHIPPED' },
  })
  assert(shipped.order.status === 'SHIPPED', '履约中订单应能推进到已发货')
  const dashboard = await request('/admin/dashboard', { token: adminToken })
  assert(dashboard.totalOrders >= 1 && Array.isArray(dashboard.salesTrend), '后台仪表盘应返回真实统计')
  console.log('✓ 后台检索、合法状态流转与经营统计')

  await request('/cart/items', {
    method: 'POST', token: customerToken, body: { productId: product.id, quantity: 1 },
  })
  const beforeSecondOrder = await request(`/products/${product.id}`)
  const secondOrder = (await request('/checkout', {
    method: 'POST',
    token: customerToken,
    body: { addressId: address.id, paymentMethod: 'MOCK' },
  })).order
  const cancelled = await request(`/orders/${secondOrder.id}/cancel`, { method: 'POST', token: customerToken, body: {} })
  assert(cancelled.order.status === 'CANCELLED', '待支付订单应可取消')
  const productAfterCancel = await request(`/products/${product.id}`)
  assert(productAfterCancel.product.stock === beforeSecondOrder.product.stock, '取消订单应恢复全部扣减库存')
  console.log('✓ 取消订单与库存回滚')

  const productInput = {
    sku: `SMOKE-${runId}`.toUpperCase(),
    name: '冒烟测试商品',
    slug: `smoke-${runId}`,
    subtitle: '用于验证后台商品生命周期',
    description: '仅用于可丢弃环境的自动化测试商品描述。',
    story: '创建、更新、检索并归档这款商品，验证历史订单快照与公开目录隔离。',
    style: 'IPA', origin: '中国 · 上海', abv: 5, ibu: 20, volumeMl: 500,
    priceCents: 1234, compareAtPriceCents: 1500, stock: 7,
    imageUrl: 'https://images.unsplash.com/photo-1566633806327-68e152aaf26d?auto=format&fit=crop&w=1200&q=80',
    galleryUrls: [], featured: false, status: 'ACTIVE', rating: 4.5,
  }
  const createdProduct = (await request('/admin/products', {
    method: 'POST', token: adminToken, body: productInput,
  })).product
  assert(createdProduct.id > 0 && createdProduct.sku === productInput.sku, '后台应能创建商品')
  const updatedProduct = (await request(`/admin/products/${createdProduct.id}`, {
    method: 'PUT', token: adminToken,
    body: { ...productInput, priceCents: 2345, compareAtPriceCents: 2600, stock: 9 },
  })).product
  assert(updatedProduct.priceCents === 2345 && updatedProduct.stock === 9, '后台商品更新应持久化')
  const adminProducts = await request(`/admin/products?page=1&pageSize=20&search=${encodeURIComponent(productInput.sku)}`, { token: adminToken })
  assert(adminProducts.items.some((item) => item.id === createdProduct.id), '后台商品搜索应找到新商品')
  await request(`/admin/products/${createdProduct.id}`, { method: 'DELETE', token: adminToken })
  await request(`/products/${createdProduct.id}`, { expected: 404 })
  console.log('✓ 后台商品创建、编辑、搜索、归档与公开目录隔离')

  const users = await request(`/admin/users?page=1&pageSize=20&search=${encodeURIComponent(customerEmail)}`, { token: adminToken })
  const customer = users.items.find((item) => item.email === customerEmail)
  assert(customer?.id, '后台用户搜索应找到冒烟测试顾客')
  await request(`/admin/users/${customer.id}/active`, {
    method: 'PATCH', token: adminToken, body: { active: false },
  })
  await request('/cart', { token: customerToken, expected: 401 })
  await request('/auth/login', {
    method: 'POST', body: { email: customerEmail, password: 'Smoke123!' }, expected: 401,
  })
  await request(`/admin/users/${customer.id}/active`, {
    method: 'PATCH', token: adminToken, body: { active: true },
  })
  const reactivated = await request('/auth/login', {
    method: 'POST', body: { email: customerEmail, password: 'Smoke123!' },
  })
  assert(reactivated.accessToken, '恢复启用后应能重新登录')
  console.log('✓ 用户启停用、旧令牌即时失效与恢复登录')

  console.log(`\n全部冒烟检查通过。测试订单：${order.orderNo}（已发货）、${secondOrder.orderNo}（已取消）`)
}

main().catch((error) => {
  console.error(`\n冒烟测试失败：${error.message}`)
  process.exitCode = 1
})
