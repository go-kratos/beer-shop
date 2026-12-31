import { beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { Route, Routes } from 'react-router'
import LoginPage from '../pages/LoginPage'
import { ProductCard } from '../components/products/ProductCard'
import { apiClient } from '../lib/api'
import { useAuthStore } from '../store/auth'
import { useUiStore } from '../store/ui'
import type { Product } from '../types'
import { customer, TestProviders } from './utils'

const product: Product = {
  id: 7, sku: 'MALT-IPA-007', name: '柚见夏天', slug: 'citrus-ipa', subtitle: '明亮柑橘香，轻盈易饮',
  description: '真实商品描述', story: '真实商品故事', style: '社交 IPA', origin: '中国 · 上海', abv: 4.5, ibu: 28,
  volumeMl: 330, priceCents: 2900, compareAtPriceCents: 3200, stock: 20, imageUrl: '/beer-placeholder.svg',
  galleryUrls: [], featured: true, status: 'ACTIVE', rating: 4.7, createdAt: '2026-01-01T00:00:00Z', updatedAt: '2026-01-01T00:00:00Z',
}

describe('关键顾客流程', () => {
  beforeEach(() => { localStorage.clear(); useAuthStore.getState().clearAuth(); useUiStore.getState().setCartOpen(false) })

  it('商品卡片将真实加购请求发送到 API 并打开购物车', async () => {
    useAuthStore.getState().setAuth('cart-token', customer)
    const adapter = vi.fn(async (config) => ({
      data: { items: [], itemCount: 1, subtotalCents: 2900, shippingCents: 1200, discountCents: 0, totalCents: 4100 },
      status: 200, statusText: 'OK', headers: {}, config,
    }))
    apiClient.defaults.adapter = adapter
    const user = userEvent.setup()
    render(<TestProviders><Routes><Route path="/" element={<ProductCard product={product} />} /></Routes></TestProviders>)
    await user.click(screen.getByRole('button', { name: '将柚见夏天加入购物车' }))
    expect(adapter).toHaveBeenCalledOnce()
    expect(adapter.mock.calls[0][0].url).toBe('/cart/items')
    expect(JSON.parse(adapter.mock.calls[0][0].data)).toEqual({ productId: 7, quantity: 1 })
    expect(useUiStore.getState().cartOpen).toBe(true)
  })

  it('登录成功后写入集中认证状态并回到原页面', async () => {
    apiClient.defaults.adapter = async (config) => ({
      data: { accessToken: 'new-token', tokenType: 'Bearer', expiresIn: 7200, user: customer },
      status: 200, statusText: 'OK', headers: {}, config,
    })
    const user = userEvent.setup()
    render(<TestProviders route={{ pathname: '/login', state: { from: '/cart' } }}><Routes><Route path="/login" element={<LoginPage />} /><Route path="/cart" element={<div>受保护购物车</div>} /></Routes></TestProviders>)
    await user.type(screen.getByLabelText('邮箱地址'), 'demo@beer.shop')
    await user.type(screen.getByLabelText('密码'), 'Demo123!')
    await user.click(screen.getByRole('button', { name: '登 录' }))
    expect(await screen.findByText('受保护购物车')).toBeInTheDocument()
    expect(useAuthStore.getState().accessToken).toBe('new-token')
    expect(useAuthStore.getState().user?.email).toBe('demo@beer.shop')
  })
})
