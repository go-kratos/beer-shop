# 架构设计

> 业务系统与 CI/CD 的统一视图请参见[完整架构说明](architecture.md)。

Beer Shop 是一个以精酿啤酒为例的完整商城。本次重构不再保留无法连通的九个空壳服务，而是采用 **Kratos v3 模块化单体**：领域边界保持独立，订单与库存共享一个数据库事务，部署只需要一个 API 实例。业务增长后仍可沿 `biz` 的 repository 接口和 Protobuf 契约拆分服务。

## 技术基线

| 层 | 技术 |
| --- | --- |
| API | Protobuf、Kratos v3 HTTP/gRPC、OpenAPI |
| 领域 | Go、GORM、bcrypt、JWT v5 |
| 数据 | PostgreSQL 19；Redis 8 用于非关键缓存与限流 |
| 前端 | React 19、TypeScript 7、Vite 8、Ant Design 6 |
| 状态 | TanStack Query 管理服务端状态，Zustand 管理认证与少量 UI 状态 |
| 交付 | 多阶段 Docker 构建、Docker Compose、Nginx |

精确版本及来源见 [版本矩阵](versions.md)，接口字段见 [重构契约](refactor-contract.md)。

## 目录与依赖规则

```text
api/beershop/v1/       Protobuf 契约及生成的 HTTP/gRPC 代码
cmd/server/           进程入口与 Wire 依赖注入
configs/              无敏感信息的运行配置
internal/
  conf/               配置结构与生成代码
  server/             传输、中间件、健康检查、服务注册
  service/            DTO 与领域对象转换、请求校验
  biz/                领域模型、业务规则、repository 接口
  data/               GORM PO、repository 实现、迁移与种子数据
web/                  商城与管理后台 SPA
deploy/               镜像、Nginx 和部署配置
```

依赖只能由外向里：`service -> biz <- data`。`biz` 不依赖 HTTP、GORM 或 PostgreSQL；`service` 不直接访问数据库；`data` 不引用 Protobuf DTO。这样业务规则可以通过内存 repository 独立测试，存储实现也可以替换。

## 领域划分

- **认证与用户**：邮箱唯一注册、bcrypt 密码哈希、JWT 签发和验证、顾客/管理员角色、账号启停。
- **商品目录**：商品、风格、价格、库存、上下架、筛选排序；公开接口只暴露 ACTIVE 商品。
- **购物车**：每个用户每款商品一条记录，由服务端读取实时价格和库存并统一计价。
- **地址**：按用户隔离，支持默认地址；下单时复制地址快照，后续修改地址不会影响历史订单。
- **交易**：订单、订单行、支付状态、履约状态；MOCK 支付明确用于演示，不采集银行卡号或 CVV。
- **后台**：经营指标、商品维护、订单状态推进、用户管理，所有接口同时验证 JWT 和 ADMIN 角色。

## 下单一致性

一次 checkout 在一个 PostgreSQL 事务中完成：

1. 从 JWT 获取用户，不接受客户端传入用户 ID。
2. 读取该用户地址和购物车；验证地址归属及购物车非空。
3. 按固定顺序锁定相关商品行，重新检查 ACTIVE 状态、库存和实时价格。
4. 使用整数分计算商品小计、运费、优惠和应付总额。
5. 扣减库存，创建订单及包含名称、单价、图片的订单行快照。
6. 清空购物车并提交；任一步失败均回滚。

取消仅允许待支付订单，并在事务中恢复库存。重复支付、重复取消和非法状态跳转返回明确业务错误。管理端仅可沿 `PENDING_PAYMENT -> PAID -> PROCESSING -> SHIPPED -> COMPLETED` 前进；待支付订单可以取消。

## 金额与优惠

- 数据库存储和 API 传输均使用人民币分，避免二进制浮点误差。
- 商品小计满 199 元免运费，否则运费 12 元；空购物车运费为 0。
- `WELCOME10` 在商品小计满 99 元时优惠 10%，最多优惠 30 元。
- 结算金额始终由服务端计算，前端展示不能作为扣减或支付依据。

## 认证与安全

- JWT 使用 HS256，包含 `sub`、`role`、`iss`、`aud`、`iat`、`exp`；密钥来自环境变量。
- 公共接口仅包括登录、注册和商品查询；其他操作需要有效登录态。
- 用户 ID 取自 claims；地址、购物车、订单查询附带用户条件，避免水平越权。
- 管理接口单独进行 ADMIN 授权；管理员不能停用自己的账号。
- 密码永不写入日志或响应；不保存原始银行卡数据；密钥不进入镜像或 Git。
- 同源部署通过 Nginx 反向代理 API，跨域来源采用显式配置，而不是带凭证的通配符。

## 可用性

- `/healthz` 表示进程存活，`/readyz` 检查数据库连接。
- Redis 故障只影响缓存和增强限流，不影响商品与订单的数据库事实源。
- Kratos 管理 HTTP/gRPC 生命周期和优雅退出；数据库及 Redis 连接由进程清理函数关闭。
- Nginx 提供 SPA 深链回退、API 代理、安全响应头与静态资源缓存。

## 测试策略

- 领域单元测试：计价、鉴权、状态机、库存与回滚规则。
- 仓储/服务测试：用户隔离、输入校验、错误映射和 DTO 转换。
- 前端测试：金额格式化、HTTP 鉴权与 401、路由守卫、关键交互。
- 集成交付验证：Go test/vet/build、前端 typecheck/test/build、Compose 配置与容器健康检查、浏览器核心交易流程。
