# 版本矩阵

核对日期：2026-12-31。以下均为核实时官方可获取的最新稳定版本； contrib 的 Go 伪版本会锁定完整提交，不使用浮动 `latest`。

| 组件 | 锁定版本 | 官方来源 |
| --- | --- | --- |
| Go | 1.27.5 | [Go 下载元数据](https://go.dev/dl/?mode=json) |
| Kratos | v3.0.0 | [Kratos Releases](https://github.com/go-kratos/kratos/releases/tag/v3.0.0) |
| Buf / Wire | v1.76.0 / v0.6.0 | [Buf Releases](https://github.com/bufbuild/buf/releases/tag/v1.76.0) / [Wire Releases](https://github.com/google/wire/releases/tag/v0.6.0) |
| Protobuf Go | v1.36.12 | [Go Proxy](https://proxy.golang.org/google.golang.org/protobuf/@latest) |
| gRPC Go | v1.86.0 | [gRPC Go Releases](https://github.com/grpc/grpc-go/releases/tag/v1.86.0) |
| GORM | v1.31.2 | [GORM Releases](https://github.com/go-gorm/gorm/releases/tag/v1.31.2) |
| GORM PostgreSQL | v1.6.3 | [模块元数据](https://proxy.golang.org/gorm.io/driver/postgres/@v/v1.6.3.mod) |
| JWT Go | v5.4.0 | [Go Proxy](https://proxy.golang.org/github.com/golang-jwt/jwt/v5/@latest) |
| go-redis | v9.24.1 | [Go Proxy](https://proxy.golang.org/github.com/redis/go-redis/v9/@latest) |
| PostgreSQL | 19.0 | [官方发布说明](https://www.postgresql.org/docs/release/19.0/) |
| Redis Open Source | 8.12.2 | [Redis Releases](https://github.com/redis/redis/releases/tag/8.12.2) |
| Nginx | 1.31.11 | [Nginx Changes](https://nginx.org/en/CHANGES) |
| Node.js（构建与测试） | 26 | [Node.js Releases](https://nodejs.org/en/about/previous-releases) |
| React / React DOM | 19.3.1 | [React Releases](https://github.com/facebook/react/releases/tag/v19.3.1) |
| Vite | 8.4.6 | [Vite 8 公告](https://vite.dev/blog/announcing-vite8) |
| TypeScript | 7.1.2 | [TypeScript](https://www.typescriptlang.org/) |
| Ant Design | 6.7.5 | [Ant Design Releases](https://github.com/ant-design/ant-design/releases/tag/6.7.5) |
| TanStack Query | 5.109.0 | [Query Releases](https://github.com/TanStack/query/releases) |
| React Router | 8.5.5 | [Router v8 升级指南](https://reactrouter.com/8.5.5/upgrading/v7) |
| Zustand | 5.1.1 | [Zustand Releases](https://github.com/pmndrs/zustand/releases/tag/v5.1.1) |
| Vitest | 5.1.2 | [Vitest Releases](https://github.com/vitest-dev/vitest/releases/tag/v5.1.2) |
| Docsify / ReDoc（文档站） | 5.1.0 / 3.5.0 | [Docsify](https://docsify.js.org/) / [ReDoc](https://github.com/Redocly/redoc) |

## 兼容说明

- Kratos v3 要求 Go 1.25+，gRPC Go 1.86 要求 Go 1.26+；统一使用 Go 1.27.5。
- v3 日志使用 `log/slog`，JWT 中间件来自独立 contrib 模块，生成器也使用 `/v3`。
- React 与 React DOM 必须同版；Vite 8 与 Vitest 5 使用满足其 engine 要求的 Node 26。
- React Router 8 使用 `react-router` 包，不与仍停留在 7.x 的 `react-router-dom` 混装。
- `package-lock.json`、`go.mod` 和 `go.sum` 均提交，CI 使用冻结安装，避免“最新”在后续构建中漂移。
