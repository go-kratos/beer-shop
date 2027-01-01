# beer-shop dev 环境

本目录面向单节点或多节点 k3s，默认使用命名空间 `beer-shop`。ArgoCD 直接构建本目录的 Kustomize 清单，不依赖 Helm，也不会自动加载 `values.example.yaml`。

## 资源与端口

| 资源 | 工作负载 | Service / 入口 | 持久化 |
| --- | --- | --- | --- |
| Kratos API | `Deployment/api` | `api:8000`（HTTP）、`api:9000`（gRPC） | 无 |
| React/Nginx Web | `Deployment/web` | `web:8080` | 无 |
| PostgreSQL 19 | `StatefulSet/postgres` | `postgres:5432` | 2 Gi PVC |
| Redis 8 | `StatefulSet/redis` | `redis:6379` | 1 Gi PVC |

Web 镜像仍使用仓库中的 Nginx 配置，upstream 保持 `api:8000`，因此不需要额外 ConfigMap。API 启动时自动完成 GORM AutoMigrate 和幂等 seed；dev 采用单副本及 `Recreate` 更新策略，避免并发迁移。

所有容器均设置非 root 用户、`allowPrivilegeEscalation: false`、删除全部 Linux capabilities、RuntimeDefault seccomp 和只读根文件系统。临时目录、Nginx 缓存/运行目录与 PostgreSQL 共享内存使用有容量上限的 `emptyDir`。`values.example.yaml` 列出了常见可调整项。

## 首次创建 Secret

仓库不包含 Secret 资源或真实密码。ArgoCD 同步应用之前，先创建命名空间及 `beer-shop-secrets`：

```bash
kubectl apply -f infra/gitops/environments/dev/namespace.yaml

read -rsp "PostgreSQL 密码: " POSTGRES_PASSWORD; echo
read -rsp "管理员初始密码（8-72 字节）: " SEED_ADMIN_PASSWORD; echo
read -rsp "演示用户初始密码（8-72 字节）: " SEED_DEMO_PASSWORD; echo
AUTH_JWT_SECRET="$(openssl rand -base64 48)"

kubectl -n beer-shop create secret generic beer-shop-secrets \
  --from-literal=postgres-password="${POSTGRES_PASSWORD}" \
  --from-literal=auth-jwt-secret="${AUTH_JWT_SECRET}" \
  --from-literal=seed-admin-password="${SEED_ADMIN_PASSWORD}" \
  --from-literal=seed-demo-password="${SEED_DEMO_PASSWORD}"

unset POSTGRES_PASSWORD AUTH_JWT_SECRET SEED_ADMIN_PASSWORD SEED_DEMO_PASSWORD
```

PostgreSQL 密码同时用于数据库初始化和 API 连接。数据库已有数据时，更换此 Secret 不会自动修改数据库内已有角色的密码，需先按 PostgreSQL 管理流程轮换密码。seed 密码只在对应账号创建时生效，不会覆盖已有账号密码。

## 默认 Ingress

默认入口为 `http://beer-shop.local`，由 k3s 预装的 Traefik 处理。将域名替换为实际域名时，修改 `ingress.yaml` 的 `spec.rules[].host`；本地测试可把节点的 Traefik 外部地址写入 `/etc/hosts`，例如：

```text
192.168.1.10 beer-shop.local
```

生产环境建议另行配置 DNS 与 TLS；本示例不假定 cert-manager 或证书 Secret 已存在。

## 改用 LoadBalancer

在 `kustomization.yaml` 中取消以下配置的注释：

```yaml
components:
  - components/loadbalancer
```

该组件将 `Service/web` 改为 `LoadBalancer` 并删除 `beer-shop` Ingress，因此最终只会启用一种入口。切换回 Ingress 时，重新注释该组件即可。MetalLB 等地址分配组件需由平台环境另外提供。

## 镜像与存储

四个镜像的名称和标签全部集中在 `images.yaml`。业务镜像初始值如下：

- `registry.infra.svc.cluster.local:5000/beer-shop-api:sha-bootstrap`
- `registry.infra.svc.cluster.local:5000/beer-shop-web:sha-bootstrap`

CI 应将 `newTag` 更新为不可变提交标签并推送修改；k3s 节点必须能访问该集群内镜像仓库。不要长期使用 `latest` 或让多个提交共用同一个标签。

PVC 未设置 `storageClassName`，k3s 默认由 `local-path` 提供 `ReadWriteOnce` 卷。若平台另有存储类，可在两个 StatefulSet 的 `volumeClaimTemplates[].spec` 中添加 `storageClassName`。已经创建的 PVC 通常不允许直接缩小或更换存储类。

## 本地校验

```bash
kustomize build infra/gitops/environments/dev >/dev/null
kubectl kustomize infra/gitops/environments/dev >/dev/null
```

这些命令只渲染清单，不连接集群。首次运行前应确保节点已经拉取业务镜像，或节点能够访问清单中配置的镜像仓库。
