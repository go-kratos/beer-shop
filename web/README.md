# MALT·麦芽商店 Web

顾客商城与 `/admin` 运营后台共用的 React 单页应用。全部商品、购物车、地址、订单和后台数据均来自真实 `/api/v1` 接口，没有静态 mock 商品或假订单。

## 技术栈

- React 19、TypeScript 7、Vite 8
- Ant Design 6 与独立 CSS 设计系统
- React Router 8 declarative 模式（直接使用 `react-router`，不混装旧版 `react-router-dom`）
- TanStack Query 5 负责服务端缓存与失效；Zustand 5 仅保存认证与 UI 状态
- Vitest + Testing Library

## 本地运行

需要 Node.js 24+（推荐 Node.js 26）。

```bash
cp .env.example .env.local
npm ci
npm run dev
```

环境变量：

```dotenv
VITE_API_BASE_URL=/api/v1
VITE_PROXY_TARGET=http://127.0.0.1:8000
```

`VITE_API_BASE_URL` 是浏览器请求前缀，默认同源 `/api/v1`。`VITE_PROXY_TARGET` 仅供 Vite 本地开发代理使用；`/api`、`/healthz`、`/readyz` 都会转发到该地址。生产构建不会打包代理地址，应由 Nginx 处理转发与 SPA 回退。

默认演示账号（以服务端配置为准）：

- 顾客：`demo@beer.shop / Demo123!`
- 管理员：`admin@beer.shop / Admin123!`

## 验证与构建

```bash
npm test -- --run
npm run typecheck
npm run build
```

产物写入 `dist/`。生产构建按页面懒加载，并拆分 React、Ant Design 和数据请求依赖。镜像构建可直接执行 `npm ci && npm run build`。

## 页面与结构

```text
src/
├── api/             # lowerCamelCase DTO 对应的 API、Query hooks 和缓存键
├── components/
│   ├── addresses/   # 地址新增与编辑
│   ├── admin/       # 后台订单状态操作
│   ├── auth/        # 登录与管理员守卫
│   ├── cart/        # 购物车共享内容
│   ├── orders/      # 金额明细
│   ├── products/    # 真实商品卡片
│   └── ui/          # 加载、空态、错误、价格、状态等
├── layouts/         # 顾客商城与独立后台布局
├── lib/             # Axios、金额整数分工具、时间与状态格式化
├── pages/           # 顾客页面及 pages/admin 后台页面
├── store/           # 认证与购物车抽屉 UI 状态
├── styles/          # 响应式设计系统
└── test/            # 金额、API、守卫与关键流程测试
```

### 顾客端

沉浸式首页、精选/全部商品、搜索/风格/排序/分页、商品图库与数量、登录注册、购物车抽屉和独立页面、地址管理、优惠码/支付方式/备注结算、下单结果、订单列表/详情、MOCK 支付、取消与个人中心。

### 管理端 `/admin`

管理员路由守卫、经营统计与 SVG 销售趋势、最近订单与畅销榜、商品分页搜索及完整创建/编辑/归档、订单搜索筛选与状态机推进、用户搜索及启停用。归档、取消、推进和停用均有明确确认。

## 数据与可访问性约定

- API DTO 与请求使用 lowerCamelCase；金额从后端整数分格式化，不用浮点数累计金额。
- access token 由 Zustand 认证模块集中持久化，Axios 请求拦截器统一添加 `Authorization: Bearer`。
- 非登录/注册请求收到 401 时清理认证态、清空 Query 缓存并跳回登录页，同时保留原访问路径。
- mutation 成功后按领域失效商品、购物车、地址、订单和后台缓存，避免展示陈旧数据。
- 所有输入有 label，商品图有 alt，主要操作支持键盘和可见焦点；包含加载、空列表、错误与成功反馈。
- 模拟支付只用于演示，不采集银行卡号或 CVV。

## 契约补充

后端 Proto 当前还实现了 `GET /api/v1/admin/products/{id}`，用于后台直接打开任意状态商品的编辑页；该端点未列在初版 Markdown 契约的后台表格中，但响应仍为 `{product}`，字段与其他商品接口一致。
