# 基础设施验证记录

验证日期：2027-01-01。验证使用独立的临时 k3s 容器，**没有连接或修改当前生产 EKS，也没有向 GitHub 推送提交**。

## 已完成

### 离线

- 变更检测：16 项测试通过，覆盖 API-only、Web-only、共享库、双服务、删除/重命名、文档、空 diff、全零/不可达 before、`--all` 和非法输入。
- GitOps 回写：使用本地 bare Git 仓库验证 API-only、双服务、空选择、非法 tag、真实 commit 和 push。
- 所有 CI/安装脚本通过 `sh -n`；Kustomize 与 kubectl 两种构建器均通过。
- GitHub CI 中的三条 `go run sigs.k8s.io/kustomize/kustomize/v5@v5.8.3 build ...` 命令已实际执行通过。
- ArgoCD、Workflows、Events 共 14 个 CRD 已在隔离 k3s 建立；平台、dev、app-of-apps 和首次 Workflow 均通过 API Server dry-run。

### 控制面

- 临时节点：`v1.37.4+k3s1`，未使用生产 context。
- ArgoCD `v3.6.7`：server、repo-server、application-controller、applicationset-controller、dex、redis、notifications 全部 Running。
- Workflows `v4.1.8`：`workflow-controller` 和 `argo-server` Running。
- Events `v1.9.14`：controller-manager Running，native EventBus 三个 NATS Pod 均 Running。
- GitHub EventSource 和 Sensor Running；日志确认 EventBus/NATS 连接、GitHub route `/push` 激活，Sensor 订阅 main push trigger。

### 构建器

- Buildah `v1.46.1` privileged 冒烟：真实 `FROM`、`RUN` 构建成功，镜像成功推送到内部 registry。
- 已通过 registry `/v2/beer-shop-buildah-smoke/manifests/runtime-default` 查询到真实 manifest。
- 当前嵌套 Docker 节点禁止 rootless 的 `CLONE_NEWUSER`，native overlay 与 FUSE 也受到限制；最终 dev Workflow 使用**仅限构建容器的 privileged 模式**。API/Web/数据库业务容器仍全部非 root。

### 完整 CI/CD 闭环（已通过）

- 本地 Git fixture 的完整 Argo DAG 成功执行 checkout、变更检测、API/Web 并行构建、镜像 push、GitOps commit。
- 生成的业务镜像 tag 为 `sha-6ae8b1fd3201`，API/Web registry tag 列表均可查询到；随后生成 bot commit `6476586 chore(gitops): deploy sha-6ae8b1fd3201 [skip ci]`。
- ArgoCD refresh 后读取到该 commit，并自动创建 API/Web 工作负载；随后同步测试清单修正，revision 更新为 `44c6d566303531247a295c14ad186a2bc5c03442`。
- API、Web、PostgreSQL、Redis 最终均为 Ready。API 通过数据库初始化，Nginx 可通过 Web Service 访问。
- 通过 Web Service 执行 `API_BASE_URL=http://127.0.0.1:18080/api/v1 node scripts/smoke.mjs`，注册、登录、商品、购物车、地址、下单、库存扣减、模拟支付、后台履约、取消回滚、商品 CRUD、用户启停用全部通过。
- 最后一次业务验收订单为 `BS20270101A1EB674D47A746AE`（已发货）与 `BS202701017A48E9EAB63E433B`（已取消）。
- 临时 k3s 使用 `--disable=traefik`，因此 ArgoCD Application 的 Ingress 健康项保持 Progressing；`sync.status=Synced`，业务 Deployment/StatefulSet 均为 Ready，业务 smoke 通过。正式 `k3s/install.sh` 保留默认 Traefik，Ingress 需要在目标节点另行验证。

测试 fixture 中用于模拟 GitHub 的本地 Git 服务已验证 receive-pack、bot commit 和 ArgoCD 自动同步；没有向真实 GitHub 推送。

## 不声称已通过的项目

- 没有使用 GitHub 主仓库执行真实 push，也没有配置公网 webhook 证书；这些需要目标仓库和域名。临时集群中的域名、镜像源和 dummy secrets 仅用于测试，未进入交付文件。
- 没有声称 rootless Buildah 能在所有 k3s 节点运行。生产应使用独立受限构建节点，或根据节点实测结果配置自定义 profile。
