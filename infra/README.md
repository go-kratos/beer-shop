# Beer Shop 基础设施

本目录为当前单仓库提供 **k3s + Argo Workflows + Argo Events + ArgoCD** 的 CI/CD 与 GitOps 部署。业务服务仍然是 `api`（Kratos）和 `web`（React/Nginx），本地 Docker Compose 开发方式不变。实际验证结果见 [`VERIFICATION.md`](VERIFICATION.md)。

> 本地 `commit` 不会自动触发远程构建；只有 **push 到 GitHub `main`** 才进入 dev 部署流水线。PR 和其他分支继续使用根目录 `.github/workflows/ci.yml` 做检查，不直接改变 dev 环境。

## 1. 工作流

```text
GitHub main push
  -> GitHub EventSource（HMAC 校验）
  -> Sensor（仅 refs/heads/main）
  -> WorkflowTemplate
       1. 完整 clone，分析 before..after
       2. 按服务依赖并行 Buildah 构建
       3. push sha-<12位commit> 到内部 registry
       4. 串行修改 environments/dev/images.yaml
       5. bot commit [skip ci] 回写 main
  -> ArgoCD auto sync / prune / selfHeal
  -> k3s 滚动部署
```

- **增量构建**：API、Web 分别判断；`pkg`、`.dockerignore` 等共享变化会触发关联服务，未知代码路径采取安全的双方构建策略。
- **不可变镜像**：每次生成 `sha-<12位提交哈希>`，不使用容易被覆盖的 `latest`。
- **防循环**：bot 提交带 `[skip ci]`，且 `infra/` 自身不触发业务镜像构建。
- **异常场景**：首次提交、全零 before、force-push 导致 before 不可达均安全地全量构建；空 diff 不会更新 tag。
- **并发控制**：Workflow semaphore 串行化 GitOps 回写，避免多个 push 覆盖同一文件。

服务路径映射由 [`cicd/scripts/detect-services.sh`](cicd/scripts/detect-services.sh) 维护；该文件是兼容入口，实际实现与 ConfigMap 共用 [`gitops/platform/scripts/detect-services.sh`](gitops/platform/scripts/detect-services.sh)，只有一份代码。

## 2. 目录

```text
infra/
├── versions.env                    # 固定的 Argo/k3s/Buildah 版本与安装 URL
├── k3s/                            # 单节点安装和 registry 配置
├── bootstrap/                      # config/secrets 模板（真实值不入库）
├── cicd/
│   ├── bootstrap-workflow.yaml      # 首次全量构建 Workflow
│   ├── scripts/                    # 本地/测试兼容入口
│   └── tests/                      # 变更检测、真实 Git 回写测试
├── gitops/
│   ├── bootstrap/                  # ArgoCD root/app-of-apps
│   ├── platform/                   # registry、RBAC、EventBus、EventSource、Sensor、Workflow
│   └── environments/dev/           # API/Web/PostgreSQL/Redis/Ingress/Kustomize
└── scripts/                        # bootstrap 与 webhook 配置
```

## 3. 固定版本

版本来源和升级说明见 [`versions.env`](versions.env)。当前锁定：

- k3s `v1.37.4+k3s1`
- Argo CD `v3.6.7`
- Argo Workflows `v4.1.8`
- Argo Events `v1.9.14`
- Buildah `v1.46.1` immutable 镜像

Workflows 使用 release asset，Events 使用 release install manifest，Argo CD 使用同版本安装清单，避免直接跟随仓库 `latest`。

## 4. 首次部署

### 4.1 准备

- 一台专用 Linux VM/裸机，建议至少 4 vCPU、8 GiB RAM、50 GiB 磁盘。
- 将真实域名解析到该节点或 Ingress 入口：`beer-shop.example.com` 和 `webhook.example.com`。
- GitHub fine-grained token：只允许当前仓库的 contents read/write、workflows、repository hooks；建议使用独立 CI bot。
- `kubectl`、`git`、`curl`、GitHub CLI（仅配置 webhook 时需要）。
- **不要把 `KUBECONFIG` 指向生产 EKS。** 安装脚本会检查 context 和服务端是否 k3s。

`webhook.example.com` 必须有 GitHub 可访问的 HTTPS 和受信任证书。`webhook.beer-shop.local`、自签名证书仅可作为本地配置示例，不能直接用于 GitHub 公网回调。

### 4.2 推送 GitOps 配置

ArgoCD 从 GitHub `main` 读取配置，因此必须先把本目录提交并推送：

```bash
git add infra .github/workflows/ci.yml .gitignore
# 按团队流程提交并 push 到 main
```

### 4.3 安装 k3s

仅在专用节点执行：

```bash
sudo infra/k3s/install.sh
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml
kubectl get nodes
```

`k3s/registries.yaml` 仅用于单节点内部 HTTP registry，registry Service 以 NodePort `30050` 暴露，containerd 通过 mirror 访问 `127.0.0.1:30050`，避免宿主 DNS 无法解析集群 Service 名称。工作流在 build 拉取和 push 推送两个阶段都对内部地址关闭 TLS 校验；生产请改用带 TLS、认证和镜像清理策略的外部 registry，并同步修改构建参数与 Kustomize 地址。

### 4.4 配置本机密钥

```bash
cp infra/bootstrap/config.example.env infra/bootstrap/config.env
cp infra/bootstrap/secrets.example.env infra/bootstrap/secrets.env
chmod 600 infra/bootstrap/config.env infra/bootstrap/secrets.env
# 编辑两个文件，替换所有 replace-with-* 值
```

- `config.env`：独立 kubeconfig、域名、命名空间。
- `secrets.env`：GitHub token/webhook secret、数据库密码、JWT secret、seed 账号密码。
- 两个文件均被 `.gitignore` 排除，不会进入镜像或 GitOps。

### 4.5 初始化 Argo 与首个构建

```bash
infra/scripts/bootstrap.sh
```

脚本会创建 secrets、安装固定版本 Argo、同步 app-of-apps，并提交一次带唯一名称的 `beer-shop-bootstrap-*` Workflow 做 API/Web 全量构建。重复执行会使用新的 Workflow/PVC ownerReference，不会复用旧对象。只想先安装控制面：

```bash
SKIP_BOOTSTRAP_BUILD=1 infra/scripts/bootstrap.sh
# 稍后手动 kubectl apply -f infra/cicd/bootstrap-workflow.yaml
```

### 4.6 配置 GitHub webhook

先为 webhook 创建 TLS Secret（示例命令，替换证书路径）：

```bash
kubectl -n argo-events create secret tls webhook-tls \
  --cert=webhook.crt --key=webhook.key --dry-run=client -o yaml | kubectl apply -f -
WEBHOOK_PUBLIC_URL=https://webhook.example.com/push \
GITHUB_REPOSITORY=go-kratos/beer-shop \
GITHUB_WEBHOOK_SECRET='填入 secrets.env 中的值' \
infra/scripts/configure-webhook.sh
```

同时把 `gitops/platform/github-event-source.yaml` 和 `webhook-ingress.yaml` 中的示例域名改为真实域名后提交。EventSource controller 会创建 `github-eventsource-svc`，Ingress 只需指向该 Service。

## 5. 日常行为

| 变更 | 构建 |
| --- | --- |
| `cmd/`、`api/`、`internal/`、`pkg/`、`configs/`、`go.mod`、`go.sum`、API Dockerfile | API |
| `web/`、Web Dockerfile、`deploy/nginx/` | Web |
| `.dockerignore`、共享 `deploy/build/` 文件 | API + Web |
| `docs/`、`infra/`、`README`、`compose.yaml`、`scripts/smoke.mjs` | 不构建业务镜像 |
| 无法识别的代码或删除路径 | 安全地构建 API + Web |

`services.env` 与 `services.json` 会保存每个 Workflow 的分析结果。非 main 分支不会修改 dev 镜像标签；生产环境应复制 dev Kustomize，单独设置分支、域名、secret 和审批策略。

工作流默认参数位于 `gitops/platform/ci-workflow-template.yaml`：`gitServer` 默认 `https://github.com`，`gitopsPushUrl` 默认按 `GITHUB_REPOSITORY` 推导。需要企业 Git 或隔离测试时可覆盖这两个参数；`gitopsDryRun=1` 只生成本地 GitOps 提交、不 push，**不得用于生产交付**。

## 6. ArgoCD 与回滚

默认不公开 ArgoCD Ingress，使用端口转发：

```bash
kubectl -n argocd port-forward svc/argocd-server 8081:443
# 打开 https://127.0.0.1:8081，用户名 admin
kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}' | base64 -d
```

回滚一个已部署版本时，回滚对应的 GitOps tag 提交（不要删除业务历史提交）：

```bash
git revert <gitops-tag-commit>
git push origin main
# ArgoCD 自动同步回滚后的 tag
```

查看工作流和部署：

```bash
kubectl -n argo get workflows
kubectl -n argo-events get eventsources,sensors,eventbus
kubectl -n argocd get applications
kubectl -n beer-shop get pods
```

## 7. 验证

```bash
sh infra/cicd/tests/detect-services_test.sh
sh infra/cicd/tests/update-gitops_test.sh
sh -n infra/cicd/scripts/*.sh infra/cicd/tests/*.sh infra/scripts/*.sh infra/k3s/*.sh
kustomize build infra/gitops/platform >/dev/null
kustomize build infra/gitops/environments/dev >/dev/null
kustomize build infra/gitops/bootstrap >/dev/null
```

根目录 GitHub CI 也执行上述核心测试与构建。若要验证 Argo CRD，应在**隔离 k3s** 中先安装 CRD，再执行 `kubectl apply --dry-run=server -f`；不得直接对生产 context 运行。

## 8. 安全与生产注意事项

- 当前 dev 的 Buildah 构建 Pod 使用 privileged + vfs/chroot，以兼容嵌套 k3s 的 `CLONE_NEWUSER` 和 overlay 限制；该权限只给 `argo` 中的构建容器，API/Web/PostgreSQL/Redis 业务容器仍全部非 root。生产应将构建迁移到独立受限节点，或按实际节点验证结果自定义 rootless/seccomp 方案，**不要把 dev 构建权限当作安全隔离边界**。
- 内部 HTTP registry 仅适合单节点实验。生产使用 TLS、认证、镜像保留策略和外部高可用 registry。
- `secrets.env` 仅用于首装。生产推荐 External Secrets/云 Secret Manager，限制 Argo Events、Workflow 和 ArgoCD 的权限范围，开启 NetworkPolicy、审计与备份。
- EventBus 使用官方要求的最小三副本 native NATS；dev 可同节点运行，生产建议反亲和、持久化、Workflow 控制器高可用和 ArgoCD HA。
- 永远不要在当前生产 EKS context 上直接执行本目录的 `kubectl apply`。
