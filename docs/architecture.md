# Beer Shop 完整架构说明

本文描述当前代码的真实架构，覆盖业务系统、前端、Kratos 后端、数据一致性、Docker Compose、k3s、Argo CI/CD、GitOps、安全与运维。接口字段见 [API 与业务契约](refactor-contract.md)，实际验证结果见[验证记录](verification.md)和[基础设施验证记录](../infra/VERIFICATION.md)。

## 1. 架构目标与取舍

Beer Shop 是一个精酿啤酒商城，包含顾客端和运营管理端。当前采用以下原则：

1. **业务闭环优先**：注册登录、商品、购物车、地址、下单、支付、履约和后台管理使用同一套真实 API，不使用页面 mock 代替业务。
2. **模块化单体**：用户、商品、购物车、地址、订单、支付和后台在代码层保持领域边界，部署为一个 Kratos API 实例。订单与库存因此可以使用本地数据库事务，避免原多服务空壳之间无法保证一致性的跨服务调用。
3. **契约优先**：Protobuf 同时生成 HTTP、gRPC 和 OpenAPI；前端只依赖明确的 JSON DTO。
4. **数据库是事实源**：PostgreSQL 保存所有关键业务数据，Redis 只承担可降级的缓存和登录限流。
5. **不可变交付**：API/Web 使用独立镜像和不可变 commit tag，GitOps 管理部署，ArgoCD 持续消除环境漂移。
6. **安全默认**：服务端鉴权与资源归属校验、非 root 业务容器、最小权限 secrets、只读根文件系统和显式错误处理。

模块化单体并不意味着未来必须保持单体。`biz` 中的领域模型和 repository 接口保留了拆分边界；当某一领域需要独立扩展、独立数据一致性或独立合规边界时，可以沿 Protobuf 契约拆出服务。

## 2. 总体架构

```text
浏览器（商城 /admin 管理后台）
              │
              ▼
      React SPA（Vite 构建）
              │ 同源 HTTP /api/v1
              ▼
      Nginx / Ingress / Web Service
              │
              ▼
  Kratos v3 API（模块化单体）
  ┌───────────┬────────────┬─────────────┐
  │ Auth/User │ Catalog    │ Cart/Address│
  ├───────────┼────────────┼─────────────┤
  │ Order     │ MOCK Pay   │ Admin       │
  └───────────┴────────────┴─────────────┘
          │             │             │
          ▼             ▼             ▼
   PostgreSQL       Redis 可选      slog/健康检查
   （事实源）     （缓存/限流）     /healthz /readyz

GitHub main push
  -> Argo Events -> Argo Workflows
  -> API/Web 增量构建与镜像推送
  -> GitOps images.yaml 更新
  -> ArgoCD auto sync
  -> k3s Deployment/StatefulSet
```

系统有两种部署形态：

- **本地/单机开发**：Docker Compose 启动 PostgreSQL、Redis、API、Web 四个容器。
- **k3s/GitOps**：ArgoCD 从 GitOps 仓库同步同一套业务工作负载；Argo Workflows 负责构建和标签回写。

## 3. 技术栈与版本基线

| 层 | 主要技术 | 作用 |
| --- | --- | --- |
| 后端 | Go 1.27.5、Kratos v3.0.0 | HTTP/gRPC、生命周期、配置、日志、中间件 |
| 数据访问 | GORM 1.31.2、PostgreSQL driver 1.6.3 | PO、事务、行锁、迁移 |
| 数据库 | PostgreSQL 19.0 | 用户、商品、购物车、地址、订单及快照 |
| 缓存 | Redis 8.12.2、go-redis v9 | 商品详情缓存、登录限流，可故障降级 |
| API | Protobuf、gRPC、OpenAPI | 33 个业务接口及 HTTP/gRPC 绑定 |
| 前端 | React 19.3.1、TypeScript 7.1.2、Vite 8.4.6 | 单页商城与管理后台 |
| UI | Ant Design 6.7.5、React Router 8.5.5 | 组件、路由和响应式界面 |
| 服务端状态 | TanStack Query 5 | 请求缓存、加载/错误状态、失效与重取 |
| 客户端状态 | Zustand 5 | 认证 token、用户信息和少量 UI 状态 |
| 构建部署 | Docker Compose、Node 26、Nginx | 本地运行、静态资源服务、反向代理 |
| 集群 | k3s v1.37.4+k3s1 | 轻量 Kubernetes 运行环境 |
| CI/CD | Argo Workflows 4.1.8、Events 1.9.14、CD 3.6.7 | 事件、构建、GitOps 和自动部署 |
| 镜像构建 | Buildah 1.46.1 immutable | API/Web Dockerfile 构建与 registry 推送 |

精确依赖版本及官方来源见[版本矩阵](versions.md)。

## 4. 代码结构与依赖规则

```text
api/beershop/v1/       Protobuf、Go/HTTP/gRPC 生成物
cmd/server/           main、Wire 注入与生成代码
configs/              无秘密的默认配置
internal/
  conf/               配置结构与加载/环境覆盖
  server/             HTTP/gRPC、健康检查、认证、CORS
  service/            DTO <-> 领域对象转换、输入校验、用例调用
  biz/                纯领域模型、业务规则、repository 接口
  data/               GORM PO、PostgreSQL、Redis、迁移、seed
pkg/
  apijson/            HTTP JSON 行为、空数组和错误编码
  authjwt/            JWT 创建、验证和 claims
web/                  React SPA 源码、测试和 Vite 配置
deploy/               API/Web Dockerfile、Nginx、Compose 文档
scripts/              真实业务 smoke 测试
infra/                k3s、Argo、GitOps、构建和安装脚本
docs/                 架构、契约、版本和验证文档
```

后端依赖方向固定为：

```text
HTTP/gRPC DTO
     │
     ▼
  service ─────► biz ◄──── data
                    ▲
                    └── repository interface
```

- `service` 可以引用 API DTO 和 `biz`，不能直接操作 GORM/Redis。
- `biz` 只处理领域规则，不依赖 HTTP、GORM 或具体数据库。
- `data` 实现 `biz` 的 repository 接口，负责 PO、SQL、锁、缓存和存储错误映射。
- `cmd/server` 是唯一组合所有层的入口，Wire 负责依赖注入。
- `api/shop`、`app/` 下的旧空服务已经由上述模块化结构取代。

这种结构允许使用内存 repository 测试业务规则，也允许在不改变 API 契约的情况下替换存储实现。

## 5. 前端架构

### 5.1 页面与路由

商城和管理后台共享一个 React SPA，但布局、路由守卫和服务端状态分开：

- 商城：`/`、`/products`、`/products/:id`、`/login`、`/register`、`/cart`、`/addresses`、`/checkout`、`/orders`、`/profile`。
- 管理端：`/admin`、`/admin/products`、`/admin/products/new`、`/admin/products/:id/edit`、`/admin/orders`、`/admin/users`。
- 受保护页面由 `RequireAuth` 处理；管理页面由 `RequireAdmin` 处理。未登录访问后台会跳转登录并保留回跳路径。
- 前端角色守卫只改善体验，**不能替代后端 RBAC**。普通用户直接请求后台 API 仍会收到 403。

页面按路由懒加载，AntD、React、请求库和公共组件分包，兼顾首屏速度和缓存命中率。

### 5.2 状态与请求

- `apiClient` 统一设置 `/api/v1`、超时、JSON 和 `Authorization: Bearer <token>`。
- Zustand 持久化 token 和用户概要，组件不直接读写分散的 token 变量。
- TanStack Query 管理商品、购物车、订单、地址和后台查询。写操作后按域失效，例如商品变化刷新商品列表，订单变化刷新订单、购物车和统计。
- 401 统一清理认证和 Query 缓存，再携带原路径跳回登录；登录、注册本身的失败不会误触发全局退出。
- 金额全部以“分”传输，前端仅在展示时转换为人民币，不用浮点数累计订单金额。
- 加载、空态、错误、提交中、成功和权限不足均有明确 UI，不在请求失败时显示伪造商品。

### 5.3 Nginx 与浏览器安全

- 同源 `/api` 请求代理到 API，避免前端与后端端口耦合。
- `try_files` 提供 SPA 深链回退，刷新 `/products/1` 或 `/admin` 不会 404。
- 提供静态缓存、gzip、安全响应头、401 透传和健康检查代理。
- 图片 alt、键盘 focus、表单 label、移动导航、响应式网格和小屏无横向溢出属于界面基线。

## 6. 后端运行架构

### 6.1 传输与中间件

- Kratos HTTP 默认监听 `:8000`，gRPC 默认监听 `:9000`。
- Protobuf 生成 HTTP/gRPC 绑定和 OpenAPI；HTTP JSON 使用 lowerCamelCase，金额为 JSON number，状态/角色为字符串，空集合为 `[]`。
- 中间件覆盖 recovery、结构化请求日志、JWT、实时 active/RBAC、CORS allowlist 和优雅退出。
- `slog` 输出结构化日志，不记录密码、原始 token 或完整敏感 claims。
- `/healthz` 表示进程存活，`/readyz` 检查数据库连接；Redis 不是核心就绪的硬依赖。

### 6.2 配置与生命周期

`cmd/server` 加载 `configs/config.yaml`，支持 `KRATOS_*` 环境覆盖数据库、Redis、JWT 和 seed 账号。Wire 构建 repository、usecase、service 和 HTTP/gRPC server。启动时：

1. 等待 PostgreSQL 可连接并设置连接池。
2. 执行 GORM AutoMigrate。
3. 幂等创建管理员、演示用户和至少 8 款中文精酿商品。
4. 可选连接 Redis，失败时降级而不是阻止核心商城。
5. 启动 HTTP/gRPC 并处理优雅关闭。

自动迁移适合演示和开发。生产应将 schema 变更纳入可审计的迁移流程，避免多个实例同时修改数据库结构。

## 7. 数据模型与业务含义

| 表 | 关键字段与用途 |
| --- | --- |
| `users` | 邮箱唯一、姓名、角色、active、bcrypt password_hash、时间戳 |
| `products` | SKU/slug 唯一、风格、描述、价格分、库存、图片、featured、status、rating、软删除 |
| `cart_items` | 用户+商品唯一约束、数量、时间戳；不使用 Redis 作为购物车事实源 |
| `addresses` | 用户 ID、收件人、电话、省市区、详细地址、邮编、默认地址 |
| `orders` | 订单号唯一、用户、状态、支付状态/方式、金额、地址快照、备注、优惠码、时间 |
| `order_items` | 订单行商品 ID、SKU、名称快照、图片、单价分、数量、行金额 |

关键设计：

- **金额**：所有价格、运费、优惠和总额均为人民币分（int64），不使用浮点金额。
- **快照**：下单时保存商品名称、SKU、单价、图片和地址，后续编辑商品或地址不会改变历史订单。
- **软删除/归档**：商品可归档或软删除，公开目录只显示 ACTIVE；历史订单行不依赖商品当前内容。
- **用户隔离**：购物车、地址和订单查询必须带当前用户条件，不能依赖客户端传入的用户 ID。

关系可以理解为：

```text
users 1 ────────< addresses
users 1 ────────< cart_items >──────── products
users 1 ────────< orders >──────────── order_items
```

## 8. 核心业务链路

### 8.1 注册与登录

1. 邮箱规范化并校验唯一性，密码使用 bcrypt 哈希。
2. 登录时校验邮箱、密码和 active，登录限流优先使用 Redis；Redis 不可用时核心认证继续工作。
3. 签发 HS256 JWT，包含 `sub`、`role`、`iss`、`aud`、`iat`、`exp`。
4. 受保护请求不仅验证 token，还读取当前用户 active；ADMIN 同时核对数据库当前角色，防止停用/降权后旧 token 继续生效。
5. 管理员不能停用自己；停用其他账号后，该账号旧 token 立即失效。

### 8.2 商品与购物车

- 公开商品查询仅返回 ACTIVE，支持搜索、风格、精选、分页和 `featured/newest/price_asc/price_desc/rating` 排序。
- 商品详情可使用短 TTL Redis 缓存；创建、更新、归档、下单和取消会失效相关缓存。
- 加购按用户+商品唯一记录累加，本次数量和累计数量均限制在 1–99，并校验 ACTIVE 与库存。
- 服务端根据实时商品价格计算小计、运费、优惠和总额：满 199 元免运费，否则 12 元；`WELCOME10` 满 99 元减 10%，最多减 30 元。

### 8.3 下单事务

一次 checkout 在**同一个 PostgreSQL 事务**内完成：

1. 从 JWT 取得用户 ID，锁定并验证该用户地址。
2. 按固定顺序读取并锁定购物车行，拒绝空购物车。
3. 锁定相关商品，重新检查 ACTIVE、实时价格和库存。
4. 重新计算全部金额，不信任前端总价。
5. 使用带库存条件的更新扣减库存，创建订单和订单行快照。
6. 清空购物车并提交；任何一步失败，订单、库存和购物车全部回滚。

MOCK 订单初始为 `PENDING_PAYMENT/UNPAID`；货到付款直接进入 `PROCESSING/UNPAID`。MOCK 只用于演示，不保存银行卡号或 CVV，也不代表真实支付清算。

### 8.4 支付、取消和履约

状态机：

```text
PENDING_PAYMENT -> PAID -> PROCESSING -> SHIPPED -> COMPLETED
        │
        └──────────────> CANCELLED
```

- MOCK 支付要求订单属于当前用户且处于待支付，更新订单和支付状态及 `paidAt`。
- 取消只允许待支付订单，在事务中锁定订单、恢复库存并更新状态；行锁和条件更新保证并发取消只回补一次。
- 后台只能推进合法状态，不能逆向或直接跳过状态。支付后进入 `PAID`，随后 `PROCESSING`、`SHIPPED`、`COMPLETED`。
- 重复支付、重复取消、非法状态迁移返回明确业务冲突，而不是静默成功。

## 9. 管理后台

- 经营统计：已支付销售额、订单数、用户数、商品数、待支付数、低库存数、近 7 日趋势、畅销商品和最近订单。
- 商品维护：创建、读取、更新、归档，支持 SKU/slug 唯一约束和图片/库存/参数维护。
- 订单管理：按编号、用户或状态检索，查看用户、订单行和地址快照，推进合法履约状态。
- 用户管理：搜索用户、启停账号；操作实时影响旧 JWT 的有效性。
- 管理 API 与公开 API 使用独立 operation 和角色校验，不能通过修改前端角色或隐藏菜单获得权限。

## 10. 本地部署架构

`compose.yaml` 启动四个服务：

| 服务 | 职责 | 暴露与持久化 |
| --- | --- | --- |
| postgres | PostgreSQL 19 事实源 | 命名卷 `/var/lib/postgresql` |
| redis | 缓存/限流 | 命名卷 `/data`，AOF，内存策略 |
| api | Kratos HTTP/gRPC | 仅内部 8000/9000，非 root、只读根 FS |
| web | React 静态站点与 Nginx | 唯一默认入口 `127.0.0.1:8080`，非 root |

镜像采用多阶段构建：Go 静态编译 API，Node 构建前端，Nginx 运行静态文件。应用临时目录使用 tmpfs，数据库和 Redis 使用健康检查与持久卷。默认账号只用于本地演示，公网部署必须替换所有秘密并配置 HTTPS、备份和监控。

## 11. k3s 与 GitOps 资源拓扑

```text
argocd/       ArgoCD 控制面和 Application/app-of-apps
argo/         Workflow controller、argo-server、CI Workflow、构建 Pod
argo-events/  EventBus、GitHub EventSource、Sensor、webhook Ingress
infra/        内部 registry 与 PVC
beer-shop/    API、Web、PostgreSQL、Redis、应用 Ingress
```

- `beer-shop` namespace 使用 restricted Pod Security；业务容器非 root、drop capabilities、只读根文件系统。
- PostgreSQL/Redis 使用 StatefulSet 和 PVC，通过 `fsGroup` 处理数据目录权限，不需要 root init 容器。
- API 启动自动迁移/seed，dev 使用 Recreate 避免并发初始化；探针与 Compose 的 healthz/readyz 对应。
- `infra/gitops/bootstrap` 的 root Application 管理 platform Application 和 dev Application，均启用 auto sync、prune、selfHeal 和 retry。
- `environments/dev/images.yaml` 使用 ImageTagTransformer 集中管理 API/Web 和基础镜像版本，业务代码不直接修改 Deployment 中的 tag。

## 12. CI/CD 详细流程

### 12.1 事件与变更分析

GitHub main push 经过 HMAC 校验进入 EventSource，Sensor 只接受 `X-Github-Event=push` 和 `body.ref=refs/heads/main`。每个 Workflow 包含 checkout、detect、build-api/build-web、gitops 四个阶段：

1. 完整 clone，检出 after commit，保留 before/after 供 diff 使用。
2. `detect-services.sh` 分析路径并输出 `services.env` 和 `services.json`。
3. 按构建集合并行执行 API/Web 构建。
4. 成功后以 `sha-<12位哈希>` 推送镜像，串行修改 GitOps 标签并提交 bot commit。

路径规则：

| 路径 | 构建目标 |
| --- | --- |
| `cmd/`、`api/`、`internal/`、`pkg/`、`configs/`、`go.mod`、`go.sum`、API Dockerfile | API |
| `web/`、Web Dockerfile、`deploy/nginx/` | Web |
| `.dockerignore`、共享 `deploy/build/` | API + Web |
| `docs/`、`infra/`、`README`、`compose.yaml`、`scripts/smoke.mjs` | 不构建业务镜像 |
| 未识别代码/删除路径 | 安全地构建 API + Web |

全零 before、首次提交和不可达 before 会全量构建；空 diff 不改变 tag。公共目录更新会自动带上依赖它的服务，避免只修改共享库却漏构建。

### 12.2 构建与镜像仓库

- Buildah 使用固定 immutable 镜像，dev 构建 Pod 使用 privileged + vfs/chroot，以兼容嵌套 k3s 的用户命名空间和 overlay 限制；业务工作负载不继承此权限。
- `TMPDIR=/work/.buildah-tmp` 与构建上下文放在合适的真实文件系统上，避免嵌套 overlay 问题。
- API/Web 分别生成 `registry.infra.svc.cluster.local:5000/beer-shop-api:<sha>` 和 `beer-shop-web:<sha>`。
- 内部 registry 使用 NodePort `30050`，k3s containerd 通过 mirror `127.0.0.1:30050` 拉取，避免宿主 DNS 无法解析集群 Service 名称。
- 内部 HTTP registry 的 build 拉取和 push 都显式关闭 TLS 校验；生产必须换成带 TLS、认证和镜像保留策略的外部 registry，不能沿用该配置。

### 12.3 GitOps 回写与防循环

GitOps 阶段切换到目标分支最新状态，修改 `images.yaml` 后由 bot 提交并推送：

```text
chore(gitops): deploy sha-<12位提交哈希> [skip ci]
```

- bot commit 带 `[skip ci]`，且 `infra/` 不触发业务镜像构建，防止无限循环。
- Workflow semaphore 将 GitOps 回写串行化，避免并发覆盖。
- token 只用于 push，不写入 Git remote、日志或镜像。
- 支持 `gitServer`、`gitopsPushUrl` 用于企业 Git/隔离测试，`gitopsDryRun` 仅用于本地验证，不得作为生产交付路径。
- ArgoCD 检测新 commit 后自动同步新 tag；回滚时 revert 对应 GitOps 提交即可。

## 13. 安全模型

### 业务安全

- JWT 验证签名、过期、issuer、audience 和用户状态；用户 ID 不从请求信任声明之外的数据获取。
- 地址、购物车、订单、支付和取消都校验资源归属；管理操作要求 ADMIN，且核对数据库当前角色。
- 密码只存 bcrypt hash，不记录到日志或响应；不保存原始银行卡信息。
- 同源部署和显式 CORS，避免带凭证的通配符跨域。

### 交付安全

- 业务镜像以非 root 运行，API 使用 UID 10001，Web 使用 nginx 用户；文件系统只读，仅临时目录可写。
- secrets 分为应用 secrets 与 CI secrets，真实值不提交 Git；安装模板只提供 `replace-with-*` 占位符。
- GitHub token 采用最小权限原则，Argo EventSource 不需要自动注册 webhook 的写权限。
- CI Workflow 的 privileged 只用于 dev 构建 Pod，不是安全隔离边界。生产建议使用独立受限构建节点、rootless/custom profile 或外部构建服务。
- k3s 生产还应增加 NetworkPolicy、外部 Secret Manager、审计、备份、资源告警和 HA，而不是直接复制 dev 单副本配置。

## 14. 测试与运维验证

| 层级 | 验证内容 |
| --- | --- |
| 后端 | Go test/vet/build，金额、认证、权限、购物车、事务回滚、并发取消、seed、JSON 和真实路由 |
| 前端 | 15 项 Vitest 测试、类型检查、生产构建、认证守卫、401 和真实加购流程 |
| 基础设施 | 16 项变更检测测试、GitOps 本地 bare commit/push、Shell 语法、Kustomize 和 Argo CRD dry-run |
| 控制面 | ArgoCD/Workflows/Events/EventBus 启动、EventSource/Sensor 与 NATS 连接 |
| 构建交付 | API/Web 实际构建、registry tag/manifest、bot commit、ArgoCD 自动同步 |
| 业务验收 | Compose 和 k3s 中的注册、登录、商品、购物车、地址、下单、支付、取消回滚、商品 CRUD、用户启停用 |

当前完整验证证据见[验证记录](verification.md)和[基础设施验证记录](../infra/VERIFICATION.md)。临时测试集群禁用 Traefik 时，ArgoCD 的 Ingress 健康项会显示 Progressing；这不等于业务未同步，业务 Synced 和 Ready 应分别检查。

## 15. 生产演进建议

1. 将自动 schema 迁移替换为版本化迁移和发布前备份。
2. 将 MOCK 支付替换为带幂等键、支付记录、回调验签和对账的真实支付适配器。
3. 将内部 HTTP registry 换成高可用 TLS registry，并设置镜像保留和漏洞扫描。
4. 将 dev 单副本 EventBus/API/数据库替换为适合 RPO/RTO 的高可用方案。
5. 将 privileged 构建迁移到独立受限节点，针对节点能力收敛 seccomp、capability 和存储驱动。
6. 按真实流量拆分高压力领域；优先复用现有 Protobuf 契约和 repository 接口，而不是重新建立分布式事务。
7. 为 ArgoCD、Workflow、EventSource、数据库和 Redis 增加指标、告警、日志留存、链路追踪和恢复演练。

## 16. 相关文档

- [后端架构与事务设计](design_cn.md)
- [API 与业务契约](refactor-contract.md)
- [基础设施安装说明](../infra/README.md)
- [Compose 部署指南](../deploy/README.md)
- [版本矩阵](versions.md)
- [业务验证记录](verification.md)
- [基础设施验证记录](../infra/VERIFICATION.md)
