import { apiClient } from '../lib/api'
import type {
  Address,
  AddressInput,
  AuthReply,
  Cart,
  CheckoutInput,
  Dashboard,
  Order,
  OrderStatus,
  PageQuery,
  Paginated,
  Product,
  ProductInput,
  ProductQuery,
  User,
} from '../types'

export const authApi = {
  login: async (data: { email: string; password: string }) =>
    (await apiClient.post<AuthReply>('/auth/login', data)).data,
  register: async (data: { email: string; password: string; name: string }) =>
    (await apiClient.post<AuthReply>('/auth/register', data)).data,
  me: async () => (await apiClient.get<{ user: User }>('/auth/me')).data,
  logout: async () => (await apiClient.post<Record<string, never>>('/auth/logout', {})).data,
}

export const catalogApi = {
  products: async (params: ProductQuery = {}) =>
    (await apiClient.get<Paginated<Product>>('/products', { params })).data,
  product: async (id: number | string) => (await apiClient.get<{ product: Product }>(`/products/${id}`)).data.product,
  styles: async () => (await apiClient.get<{ styles: string[] }>('/products/styles')).data,
}

export const cartApi = {
  get: async () => (await apiClient.get<Cart>('/cart')).data,
  add: async (data: { productId: number; quantity: number }) =>
    (await apiClient.post<Cart>('/cart/items', data)).data,
  update: async (productId: number, quantity: number) =>
    (await apiClient.put<Cart>(`/cart/items/${productId}`, { quantity })).data,
  remove: async (productId: number) => (await apiClient.delete<Cart>(`/cart/items/${productId}`)).data,
  clear: async () => (await apiClient.delete<Cart>('/cart')).data,
}

export const addressApi = {
  list: async () => (await apiClient.get<{ items: Address[] }>('/addresses')).data,
  create: async (data: AddressInput) => (await apiClient.post<{ address: Address }>('/addresses', data)).data,
  update: async (id: number, data: AddressInput) =>
    (await apiClient.put<{ address: Address }>(`/addresses/${id}`, data)).data,
  remove: async (id: number) => (await apiClient.delete<Record<string, never>>(`/addresses/${id}`)).data,
  setDefault: async (id: number) =>
    (await apiClient.post<{ address: Address }>(`/addresses/${id}/default`, {})).data,
}

export const orderApi = {
  checkout: async (data: CheckoutInput) => (await apiClient.post<{ order: Order }>('/checkout', data)).data,
  list: async (params: PageQuery = {}) => (await apiClient.get<Paginated<Order>>('/orders', { params })).data,
  detail: async (id: number | string) => (await apiClient.get<{ order: Order }>(`/orders/${id}`)).data.order,
  pay: async (id: number) => (await apiClient.post<{ order: Order }>(`/orders/${id}/pay`, {})).data,
  cancel: async (id: number) => (await apiClient.post<{ order: Order }>(`/orders/${id}/cancel`, {})).data,
}

export const adminApi = {
  dashboard: async () => (await apiClient.get<Dashboard>('/admin/dashboard')).data,
  products: async (params: PageQuery = {}) =>
    (await apiClient.get<Paginated<Product>>('/admin/products', { params })).data,
  product: async (id: number | string) => (await apiClient.get<{ product: Product }>(`/admin/products/${id}`)).data.product,
  createProduct: async (data: ProductInput) =>
    (await apiClient.post<{ product: Product }>('/admin/products', data)).data,
  updateProduct: async (id: number, data: ProductInput) =>
    (await apiClient.put<{ product: Product }>(`/admin/products/${id}`, data)).data,
  archiveProduct: async (id: number) => (await apiClient.delete<Record<string, never>>(`/admin/products/${id}`)).data,
  orders: async (params: PageQuery & { status?: OrderStatus }) =>
    (await apiClient.get<Paginated<Order>>('/admin/orders', { params })).data,
  order: async (id: number | string) => (await apiClient.get<{ order: Order }>(`/admin/orders/${id}`)).data.order,
  updateOrderStatus: async (id: number, status: OrderStatus) =>
    (await apiClient.patch<{ order: Order }>(`/admin/orders/${id}/status`, { status })).data,
  users: async (params: PageQuery = {}) => (await apiClient.get<Paginated<User>>('/admin/users', { params })).data,
  setUserActive: async (id: number, active: boolean) =>
    (await apiClient.patch<{ user: User }>(`/admin/users/${id}/active`, { active })).data,
}
