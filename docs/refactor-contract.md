# Beer Shop 重构契约

> 本文件是后端 Protobuf、前端 TypeScript 类型与端到端验收的共同契约。所有金额均为**人民币分**的 int64，不使用浮点数；时间使用 RFC3339 字符串；JSON 字段采用 lowerCamelCase。

## 架构基线

- Go 1.27.5、Kratos v3.0.0、Protobuf/gRPC 当前稳定版。
- 一个可部署的模块化 Kratos 服务，同时提供 HTTP 与 gRPC；`internal/biz` 按 auth/catalog/cart/order/admin 划分领域，不保留旧空壳微服务。
- PostgreSQL 19.0 为事实数据源，GORM 负责数据访问与自动迁移；Redis 8.12.2 用于商品缓存/登录限流，可在测试环境禁用。
- React 19 + Vite 8 + TypeScript 7 + Ant Design 6 + TanStack Query 5 + React Router 8 + Zustand 5。
- 单页应用同时包含顾客商城和 `/admin` 管理后台；Nginx 提供 SPA 回退与 `/api` 反向代理。

## 通用约定

- Base URL：`/api/v1`。
- 认证：`Authorization: Bearer <accessToken>`，HS256 JWT，包含用户 ID、角色、issuer、audience、过期时间。
- 角色：`CUSTOMER`、`ADMIN`；后台接口必须同时验证 JWT 与 ADMIN 角色。
- 分页参数：`page` 从 1 开始，`pageSize` 默认 12、最大 100；响应含 `total`、`page`、`pageSize`。
- 错误遵循 Kratos JSON：`{code, reason, message, metadata}`；前端统一处理 401 并清理登录态。
- 空列表返回 `[]`，金额字段始终为数字，不返回 null。
- CORS 允许配置的前端来源；默认同源部署，不开放任意凭证跨域。

## 核心 DTO

### User

```ts
interface User {
  id: number
  email: string
  name: string
  role: 'CUSTOMER' | 'ADMIN'
  active: boolean
  createdAt: string
}
```

### Product

```ts
interface Product {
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
  status: 'ACTIVE' | 'DRAFT' | 'ARCHIVED'
  rating: number
  createdAt: string
  updatedAt: string
}
```

### Cart

```ts
interface CartItem {
  productId: number
  product: Product
  quantity: number
  lineTotalCents: number
}
interface Cart {
  items: CartItem[]
  itemCount: number
  subtotalCents: number
  shippingCents: number
  discountCents: number
  totalCents: number
}
```

运费规则：满 19900 分免运费，否则 1200 分；空购物车运费为 0。优惠码 `WELCOME10` 在商品小计满 9900 分时优惠 10%，最高优惠 3000 分。规则由后端统一计算。

### Address

```ts
interface Address {
  id: number
  recipient: string
  phone: string
  province: string
  city: string
  detail: string
  postalCode: string
  isDefault: boolean
}
```

### Order

```ts
type OrderStatus = 'PENDING_PAYMENT' | 'PAID' | 'PROCESSING' | 'SHIPPED' | 'COMPLETED' | 'CANCELLED'
interface OrderItem {
  productId: number
  sku: string
  productName: string
  imageUrl: string
  unitPriceCents: number
  quantity: number
  lineTotalCents: number
}
interface Order {
  id: number
  orderNo: string
  userId: number
  user?: User
  items: OrderItem[]
  status: OrderStatus
  paymentStatus: 'UNPAID' | 'PAID' | 'REFUNDED'
  paymentMethod: 'MOCK' | 'CASH_ON_DELIVERY'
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
```

## HTTP API

### 认证

| 方法 | 路径 | 权限 | 请求 | 响应 |
|---|---|---|---|---|
| POST | `/api/v1/auth/register` | 公开 | `{email,password,name}` | `AuthReply` |
| POST | `/api/v1/auth/login` | 公开 | `{email,password}` | `AuthReply` |
| GET | `/api/v1/auth/me` | 登录 | - | `{user: User}` |
| POST | `/api/v1/auth/logout` | 登录 | `{}` | `{}` |

`AuthReply = {accessToken, tokenType:'Bearer', expiresIn, user}`；注册成功后直接登录。邮箱唯一且不区分大小写；密码 8–72 字节，bcrypt 哈希。

### 商品

| 方法 | 路径 | 权限 | 说明 |
|---|---|---|---|
| GET | `/api/v1/products` | 公开 | 查询 `page,pageSize,search,style,sort,featured`；仅 ACTIVE |
| GET | `/api/v1/products/{id}` | 公开 | 商品详情，仅 ACTIVE；响应 `{product}` |
| GET | `/api/v1/products/styles` | 公开 | `{styles: string[]}` |

`sort` 支持 `featured`（默认）、`newest`、`price_asc`、`price_desc`、`rating`。列表响应 `{items: Product[],total,page,pageSize}`。

### 购物车

| 方法 | 路径 | 权限 | 请求 | 响应 |
|---|---|---|---|---|
| GET | `/api/v1/cart` | 登录 | - | `Cart` |
| POST | `/api/v1/cart/items` | 登录 | `{productId,quantity}` | `Cart` |
| PUT | `/api/v1/cart/items/{productId}` | 登录 | `{quantity}` | `Cart` |
| DELETE | `/api/v1/cart/items/{productId}` | 登录 | - | `Cart` |
| DELETE | `/api/v1/cart` | 登录 | - | `Cart` |

加购采用增量，数量范围 1–99；更新数量设 0 等价删除；每次均验证商品 ACTIVE 和库存。

### 地址

| 方法 | 路径 | 权限 | 请求 | 响应 |
|---|---|---|---|---|
| GET | `/api/v1/addresses` | 登录 | - | `{items: Address[]}` |
| POST | `/api/v1/addresses` | 登录 | Address 输入字段 | `{address}` |
| PUT | `/api/v1/addresses/{id}` | 登录 | Address 输入字段 | `{address}` |
| DELETE | `/api/v1/addresses/{id}` | 登录 | - | `{}` |
| POST | `/api/v1/addresses/{id}/default` | 登录 | `{}` | `{address}` |

严格按当前用户隔离地址；首个地址自动设为默认。

### 下单与订单

| 方法 | 路径 | 权限 | 请求/说明 | 响应 |
|---|---|---|---|---|
| POST | `/api/v1/checkout` | 登录 | `{addressId,paymentMethod,couponCode?,remark?}` | `{order}` |
| GET | `/api/v1/orders` | 登录 | 分页，只返回当前用户 | `{items,total,page,pageSize}` |
| GET | `/api/v1/orders/{id}` | 登录 | 只能读本人订单 | `{order}` |
| POST | `/api/v1/orders/{id}/pay` | 登录 | MOCK 支付，仅 PENDING_PAYMENT | `{order}` |
| POST | `/api/v1/orders/{id}/cancel` | 登录 | 仅 PENDING_PAYMENT，恢复库存 | `{order}` |

下单必须在单个数据库事务内：读取当前用户购物车和地址、逐行锁商品、校验并扣减库存、创建订单快照、清空购物车。购物车为空、地址不属于用户、库存不足均回滚。订单号格式 `BS<UTC 日期><随机/序列>`，全局唯一。MOCK 是明确标注的演示支付，不保存银行卡或 CVV。

### 管理后台

所有接口要求 ADMIN：

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/admin/dashboard` | 销售与经营统计 |
| GET | `/api/v1/admin/products` | 含全部状态，支持分页/search |
| GET | `/api/v1/admin/products/{id}` | 读取任意状态商品，响应 `{product}` |
| POST | `/api/v1/admin/products` | 创建商品，响应 `{product}` |
| PUT | `/api/v1/admin/products/{id}` | 更新商品完整字段，响应 `{product}` |
| DELETE | `/api/v1/admin/products/{id}` | 软删除/归档；有订单记录时保留快照 |
| GET | `/api/v1/admin/orders` | 全量订单，支持分页/status/search |
| GET | `/api/v1/admin/orders/{id}` | 订单及用户详情 |
| PATCH | `/api/v1/admin/orders/{id}/status` | `{status}`，校验状态机 |
| GET | `/api/v1/admin/users` | 用户分页/search |
| PATCH | `/api/v1/admin/users/{id}/active` | `{active}`；禁止停用当前管理员自身 |

Dashboard 响应：

```ts
interface Dashboard {
  totalRevenueCents: number
  totalOrders: number
  totalUsers: number
  totalProducts: number
  pendingOrders: number
  lowStockProducts: number
  salesTrend: {date: string, revenueCents: number, orders: number}[]
  recentOrders: Order[]
  topProducts: {productId: number, name: string, quantity: number, revenueCents: number}[]
}
```

状态机：`PENDING_PAYMENT -> PAID | CANCELLED`，`PAID -> PROCESSING`，`PROCESSING -> SHIPPED`，`SHIPPED -> COMPLETED`；后台不可逆向跳转，取消仅限待支付。MOCK 支付后用户订单进入 PAID，货到付款创建后进入 PROCESSING 且支付状态 UNPAID。

## 运维与验收

- 启动时迁移 schema，并以幂等方式写入至少 8 款中文精酿商品及演示顾客/管理员账号。
- `/healthz` 只表示进程存活；`/readyz` 检查数据库，Redis 故障不得导致核心商城不可用。
- 默认演示账号：`demo@beer.shop / Demo123!`、`admin@beer.shop / Admin123!`；允许通过环境变量覆盖，生产文档必须要求修改。
- Docker Compose 启动 PostgreSQL、Redis、API、Web 四个服务，带健康检查、持久卷与启动依赖。
- 验收覆盖：注册登录、商品筛选详情、加购改量、地址、下单、模拟支付、取消回滚、后台商品与订单管理、响应式页面、单元测试和生产构建。
