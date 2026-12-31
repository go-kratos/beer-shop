export type Role = 'CUSTOMER' | 'ADMIN'
export type ProductStatus = 'ACTIVE' | 'DRAFT' | 'ARCHIVED'
export type OrderStatus =
  | 'PENDING_PAYMENT'
  | 'PAID'
  | 'PROCESSING'
  | 'SHIPPED'
  | 'COMPLETED'
  | 'CANCELLED'
export type PaymentMethod = 'MOCK' | 'CASH_ON_DELIVERY'

export interface User {
  id: number
  email: string
  name: string
  role: Role
  active: boolean
  createdAt: string
}

export interface AuthReply {
  accessToken: string
  tokenType: 'Bearer'
  expiresIn: number
  user: User
}

export interface Product {
  id: number
  sku: string
  name: string
  slug: string
  subtitle: string
  description: string
  story: string
  style: string
  origin: string
  abv: number
  ibu: number
  volumeMl: number
  priceCents: number
  compareAtPriceCents: number
  stock: number
  imageUrl: string
  galleryUrls: string[]
  featured: boolean
  status: ProductStatus
  rating: number
  createdAt: string
  updatedAt: string
}

export type ProductInput = Omit<Product, 'id' | 'createdAt' | 'updatedAt'>

export interface ProductQuery {
  page?: number
  pageSize?: number
  search?: string
  style?: string
  sort?: 'featured' | 'newest' | 'price_asc' | 'price_desc' | 'rating'
  featured?: boolean
}

export interface PageQuery {
  page?: number
  pageSize?: number
  search?: string
}

export interface Paginated<T> {
  items: T[]
  total: number
  page: number
  pageSize: number
}

export interface CartItem {
  productId: number
  product: Product
  quantity: number
  lineTotalCents: number
}

export interface Cart {
  items: CartItem[]
  itemCount: number
  subtotalCents: number
  shippingCents: number
  discountCents: number
  totalCents: number
}

export interface Address {
  id: number
  recipient: string
  phone: string
  province: string
  city: string
  detail: string
  postalCode: string
  isDefault: boolean
}

export type AddressInput = Omit<Address, 'id'>

export interface OrderItem {
  productId: number
  sku: string
  productName: string
  imageUrl: string
  unitPriceCents: number
  quantity: number
  lineTotalCents: number
}

export interface Order {
  id: number
  orderNo: string
  userId: number
  user?: User
  items: OrderItem[]
  status: OrderStatus
  paymentStatus: 'UNPAID' | 'PAID' | 'REFUNDED'
  paymentMethod: PaymentMethod
  subtotalCents: number
  shippingCents: number
  discountCents: number
  totalCents: number
  shippingAddress: Address
  remark: string
  couponCode: string
  createdAt: string
  updatedAt: string
  paidAt?: string
}

export interface CheckoutInput {
  addressId: number
  paymentMethod: PaymentMethod
  couponCode?: string
  remark?: string
}

export interface Dashboard {
  totalRevenueCents: number
  totalOrders: number
  totalUsers: number
  totalProducts: number
  pendingOrders: number
  lowStockProducts: number
  salesTrend: { date: string; revenueCents: number; orders: number }[]
  recentOrders: Order[]
  topProducts: { productId: number; name: string; quantity: number; revenueCents: number }[]
}

export interface ApiErrorBody {
  code?: number
  reason?: string
  message?: string
  metadata?: Record<string, string>
}
