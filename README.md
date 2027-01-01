# MALT · Beer Shop

基于 **Kratos v3** 的完整精酿啤酒商城：Go 后端、React 管理端与顾客端、PostgreSQL、Redis，以及 Docker Compose 一键部署。

这不是只展示目录结构的示例。注册登录、商品检索、购物车、地址、事务下单、模拟支付、订单履约和后台管理均连接到同一套真实 API。原项目的空实现、错误路由、静态 mock 和不安全银行卡模型已移除。

## 功能

### 顾客商城

- 响应式首页、商品搜索、风格筛选、排序、分页和商品详情
- 邮箱注册登录、JWT 会话、账户信息与地址管理
- 加购、数量修改、库存校验、运费与优惠码实时计价
- 事务下单、MOCK 演示支付、待支付取消与库存恢复
- 订单列表、订单详情和完整状态展示

### 管理后台

- 销售额、订单、顾客、商品、待办和低库存统计
- 商品创建、编辑、上下架/归档与库存维护
- 全量订单检索、详情和受约束的履约状态流转
- 顾客列表、搜索和账号启停
- 独立管理员鉴权和角色守卫

## 技术栈

| 层 | 版本与技术 |
| --- | --- |
| 后端 | Go 1.27.5、Kratos v3.0.0、GORM 1.31.2、JWT 5.4.0 |
| 数据 | PostgreSQL 19.0、Redis 8.12.2 |
| 前端 | React 19.3.1、TypeScript 7.1.2、Vite 8.4.6、Ant Design 6.7.5 |
| 状态与路由 | TanStack Query 5、React Router 8、Zustand 5 |
| 部署 | Node 26、Nginx、Docker Compose |

完整锁定版本与官方来源见 [版本矩阵](docs/versions.md)。

## 一键启动

前置条件：Docker 与 Docker Compose v2。

```bash
cp .env.example .env
# 本地演示可直接使用；公网部署前修改所有密码和 KRATOS_AUTH_JWT_SECRET
make docker-up
```

访问：

- 商城：<http://127.0.0.1:8080>
- 管理后台：<http://127.0.0.1:8080/admin>
- API 健康检查：<http://127.0.0.1:8080/healthz>

演示账号：

| 角色 | 邮箱 | 密码 |
| --- | --- | --- |
| 顾客 | `demo@beer.shop` | `Demo123!` |
| 管理员 | `admin@beer.shop` | `Admin123!` |

停止服务：

```bash
make docker-down
```

> `MOCK` 是用于演示完整状态流转的模拟支付，不是真实支付渠道。项目不会收集或存储银行卡号、CVV。公网部署前请阅读[部署指南](deploy/README.md)，更换所有演示凭据并配置 HTTPS、备份与监控。

## 本地开发

### 环境

- Go 1.27.5
- Node.js 26 与 npm
- PostgreSQL 19、Redis 8（也可以用 Compose 仅启动数据服务）
- Make、Buf（代码生成时）

### 安装与生成

```bash
make init
make generate
```

### 启动 API

```bash
export KRATOS_DATABASE_SOURCE='host=127.0.0.1 port=5432 user=beer password=beer dbname=beer_shop sslmode=disable TimeZone=UTC'
export KRATOS_REDIS_ADDR='127.0.0.1:6379'
export KRATOS_AUTH_JWT_SECRET='replace-with-at-least-32-random-characters'
go run ./cmd/server -conf ./configs
```

API 默认监听 HTTP `:8000` 和 gRPC `:9000`。

### 启动前端

```bash
cd web
npm ci
npm run dev
```

Vite 开发服务器会把 `/api` 和健康检查代理到 `127.0.0.1:8000`，避免跨域和重复配置。

## 验证

```bash
# 后端单元/集成测试、静态检查和构建
make test

# 前端类型检查、测试与生产构建
cd web
npm run typecheck
npm test -- --run
npm run build

# 对已启动的可丢弃演示环境执行真实业务闭环
cd ..
node scripts/smoke.mjs
```

冒烟测试会创建测试顾客、地址和订单，请勿对保留数据的环境运行。

## 项目结构

```text
.
├── api/beershop/v1/       # Protobuf 与生成的 HTTP/gRPC/OpenAPI 代码
├── cmd/server/           # Kratos 进程入口与 Wire 注入
├── configs/              # API 配置
├── internal/
│   ├── biz/              # 纯领域模型、规则和 repository 接口
│   ├── data/             # GORM、PostgreSQL、Redis、迁移与种子数据
│   ├── service/          # DTO 转换、校验和用例调用
│   └── server/           # HTTP/gRPC、中间件、鉴权和健康检查
├── web/                  # React 商城与 /admin 管理后台
├── deploy/               # 镜像、Nginx 与部署配置
├── scripts/smoke.mjs     # 真实 API 端到端冒烟测试
└── docs/                 # 架构、契约和版本文档
```

## 文档

- [完整架构说明](docs/architecture.md)
- [架构设计](docs/design_cn.md)
- [API 与业务契约](docs/refactor-contract.md)
- [部署指南](deploy/README.md)
- [版本矩阵](docs/versions.md)
- [基础设施与 CI/CD](infra/README.md)
- [基础设施验证记录](infra/VERIFICATION.md)
- [最终验证记录](docs/verification.md)
- [前端说明](web/README.md)

## License

[MIT](LICENSE) · 原项目版权归原贡献者，重构代码沿用同一许可证。
