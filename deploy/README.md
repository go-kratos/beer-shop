# Beer Shop Docker Compose 部署

本目录当前只维护 **Docker Compose** 部署。旧的微服务 Compose 文件和 Kubernetes 清单已经删除，不再适用于重构后的单体 Kratos API。

## 架构与镜像

- `web`：Node 26 构建 Vite 静态资源，官方 `nginx:1.31.11-alpine` 显式以 `nginx` 非 root 用户监听容器端口 8080。`nginxinc/nginx-unprivileged` 的 1.31.11 和 1.30.9 精确标签实测均返回 `manifest unknown`，因此采用已验证可拉取的官方最新 mainline 镜像并自行降权，而不是保留过期的 1.29。
- `api`：Go 1.27.5 多阶段构建，静态编译 `cmd/server`，Alpine 最小运行时以 UID/GID 10001 运行。
- `postgres`：`postgres:19.0-alpine`，事实数据源，使用命名卷。
- `redis`：`redis:8.12.2-alpine`，缓存与登录限流，开启 AOF 持久化并限制内存。

只有 Web 默认发布到宿主的 `8080` 端口。API 的 HTTP 8000、gRPC 9000，以及 PostgreSQL、Redis 都只在 Compose 内部网络中可达。Nginx 将完整 `/api/...` 路径转发给 API，不吞掉前缀，也不拦截后端 401。

## 一键启动

前置条件：支持 Compose v2 的 Docker Engine。容器构建不要求宿主机安装 Go 或 Node。

```bash
docker compose up --build -d
# 或
make docker-up
```

本地体验可以直接使用内置默认值；它们**仅供本机演示，不是生产安全配置**。如需覆盖默认值：

```bash
cp .env.example .env
# 编辑 .env 后再启动
docker compose up --build -d
```

首次启动会自动完成数据库迁移，并幂等写入演示商品和账号。等待健康检查通过：

```bash
docker compose ps
docker compose logs --tail=200 -f api
```

服务地址：

| 用途 | 地址 |
| --- | --- |
| 商城 | `http://localhost:8080/` |
| 管理后台 | `http://localhost:8080/admin` |
| 存活检查（经 Web 代理） | `http://localhost:8080/healthz` |
| 就绪检查（经 Web 代理，检查数据库） | `http://localhost:8080/readyz` |

本地默认账号：

| 角色 | 邮箱 | 密码 |
| --- | --- | --- |
| 顾客 | `demo@beer.shop` | `Demo123!` |
| 管理员 | `admin@beer.shop` | `Admin123!` |

修改 Web 宿主端口时，在 `.env` 设置 `WEB_PORT`，例如 `WEB_PORT=8088`，然后访问 `http://localhost:8088`。

## 常用操作

```bash
# 校验最终 Compose 配置
docker compose config

# 查看状态和日志
docker compose ps
docker compose logs --tail=200 -f

# 重新构建并滚动替换应用容器
docker compose up --build -d api web

# 停止服务；默认保留 postgres-data 与 redis-data
docker compose down
```

`make docker-down` 同样不会删除卷。不要在需要保留数据时执行 `docker compose down -v`，也不要手工删除 Docker 命名卷。

## 环境变量与生产安全

`.env.example` 列出了全部部署变量及中文说明。Compose 根据 `POSTGRES_DB`、`POSTGRES_USER`、`POSTGRES_PASSWORD` 和 `POSTGRES_SSLMODE` 构造后端 `KRATOS_DATABASE_SOURCE`；DSN 中的密码若包含空格、单引号或反斜杠，需要按 libpq 规则转义，建议随机密码只使用字母和数字。

生产上线前至少完成以下事项：

1. 复制并保护 `.env`（建议 `chmod 600 .env`），覆盖所有本地默认密码、管理员/演示账号密码和 JWT 密钥。JWT 密钥使用独立的高熵随机值，例如 `openssl rand -base64 48`，不得使用仓库中的示例。
2. 生产环境设置合适的 `POSTGRES_SSLMODE`；若数据库仍只位于同一可信 Compose 网络，应评估网络隔离、主机安全与流量加密要求，而不是把 `disable` 当作通用生产方案。
3. 不发布 PostgreSQL、Redis 或 API 端口，不沿用演示账号默认凭据。生产如需暴露服务，应通过受控 TLS 入口接入 Web 8080，并限制宿主防火墙来源。
4. 使用独立密钥管理、定期备份、日志采集和资源告警。环境变量会出现在容器配置中，应按敏感信息限制 Docker API 和宿主权限。
5. `.env` 已被 `.dockerignore` 排除，不会进入构建上下文；不要把真实密钥写入 Dockerfile、Nginx 配置或镜像层。

## 数据卷、备份与恢复

命名卷：

- `postgres-data` 挂载到 `/var/lib/postgresql`。PostgreSQL 18+ 官方镜像已更改布局，PG19 默认实际数据位于 `/var/lib/postgresql/19/docker`；**不要再把卷挂到旧的 `/var/lib/postgresql/data`**。参见[官方镜像说明](https://github.com/docker-library/docs/blob/master/postgres/README.md#pgdata)。
- `redis-data` 挂载到 `/data`，保存 Redis AOF。核心业务数据以 PostgreSQL 为准。

升级前先生成 PostgreSQL 一致性逻辑备份并检查文件非空：

```bash
mkdir -p backups
docker compose exec -T postgres sh -c \
  'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' \
  > "backups/beer-shop-$(date +%Y%m%d%H%M%S).dump"
```

建议定期在独立环境验证恢复。恢复到目标空数据库时，可将备份通过标准输入传给 `pg_restore`，并在执行前再次确认目标服务与数据库，避免覆盖生产数据：

```bash
docker compose exec -T postgres sh -c \
  'pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner --no-privileges' \
  < backups/beer-shop-YYYYMMDDhhmmss.dump
```

## 升级

1. 阅读应用与数据库发布说明，完成上述备份并验证可恢复。
2. 同一大版本内更新应用：拉取/构建新镜像后执行 `docker compose up --build -d`；API 启动时自动迁移 schema。
3. PostgreSQL 大版本升级不能直接拿旧数据目录启动新镜像。先在旧版本上导出逻辑备份，再用**新的空卷**启动目标版本并恢复，或按官方 `pg_upgrade` 流程迁移。不要仅修改镜像标签后复用旧大版本数据。
4. 升级后检查 `docker compose ps`、`/healthz`、`/readyz`、登录和关键下单流程。

## 故障排查

- Web 返回 502：检查 `docker compose logs api`，以及 PostgreSQL/Redis 健康状态。
- Go 模块下载超时：默认使用 `goproxy.cn` 并通过 `go.sum` 校验模块；如需官方源或企业内部镜像，可执行 `docker compose build --build-arg GOPROXY=https://proxy.golang.org,direct api` 后重新 `up -d`。
- API 一直未就绪：`/readyz` 依赖数据库，检查 DSN、数据库初始化与迁移日志；Redis 故障不应阻断核心商城。
- 修改 `.env` 后未生效：重新执行 `docker compose up -d`。PostgreSQL 的 `POSTGRES_*` 初始化变量只对**空数据卷**生效，已有数据库不会因此自动修改用户或密码。
- 清理旧构建缓存可执行 `docker builder prune`，但不要为了排障删除仍需保留的数据卷。
