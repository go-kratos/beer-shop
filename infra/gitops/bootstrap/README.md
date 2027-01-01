# ArgoCD app-of-apps 引导

本目录使用仓库 `https://github.com/go-kratos/beer-shop.git` 的 `main` 分支。root Application 指向 `infra/gitops/bootstrap`，并继续管理以下子 Application：

- `beer-shop-dev`：指向 `infra/gitops/environments/dev`，目标命名空间为 `beer-shop`。
- `beer-shop-platform`：指向 `infra/gitops/platform`，默认目标命名空间为 `argocd`；平台清单由平台任务提供，并在资源上显式指定 `argo` 或 `infra`。

三个 Application 都启用自动同步、prune、selfHeal、指数退避重试和 `CreateNamespace=true`。dev 仍提交 Namespace 清单以声明 Pod Security 标签。

## 安装顺序

1. 确认 k3s 集群已安装 ArgoCD，并且 `argocd` 命名空间可用。
2. 按 `../environments/dev/README.md` 创建 dev Secret，避免 API 与 PostgreSQL 因缺少敏感信息而失败。
3. 确认当前提交及 `infra/gitops/platform` 已推送到远端 `main`。
4. 只安装 root Application，后续对象由 ArgoCD 自动协调：

```bash
kubectl apply -f infra/gitops/bootstrap/root-application.yaml
kubectl -n argocd get application beer-shop-root beer-shop-dev beer-shop-platform
```

也可以用 Kustomize 一次性引导三个 Application：

```bash
kubectl apply -k infra/gitops/bootstrap
```

第一种方式更能体现 app-of-apps 的接管过程；不要为同一目录再创建其他 ArgoCD Application，以免重复管理。

## 访问 ArgoCD 与排查

```bash
kubectl -n argocd get application
kubectl -n argocd describe application beer-shop-dev
kubectl -n beer-shop get pods,svc,pvc,ingress
```

若平台 Application 报“路径不存在”，先确认平台代理的清单已经合入 `main`。若 dev 报缺少 `beer-shop-secrets`，按 dev 文档创建 Secret 后等待自动重试，或在 ArgoCD 中手动触发 Sync。Secret 不会被本仓库的 prune 操作删除，因为它从未被这些 Application 管理。
