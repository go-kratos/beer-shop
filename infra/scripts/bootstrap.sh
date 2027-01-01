#!/bin/sh
# 初始化专用 k3s、ArgoCD/Workflows/Events 和首个应用部署。
# 必须在目标 k3s 的独立 kubeconfig 下运行；不会读取默认生产 context。
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
CONFIG_FILE=${CONFIG_FILE:-$ROOT/infra/bootstrap/config.env}
SECRETS_FILE=${SECRETS_FILE:-$ROOT/infra/bootstrap/secrets.env}
KUBECTL=${KUBECTL:-kubectl}
SKIP_BOOTSTRAP_BUILD=${SKIP_BOOTSTRAP_BUILD:-0}
CONFIGURE_WEBHOOK=${CONFIGURE_WEBHOOK:-0}
ALLOW_NON_K3S=${ALLOW_NON_K3S:-0}

[ -f "$CONFIG_FILE" ] || { echo "缺少 $CONFIG_FILE，请从 config.example.env 复制" >&2; exit 1; }
[ -f "$SECRETS_FILE" ] || { echo "缺少 $SECRETS_FILE，请从 secrets.example.env 复制" >&2; exit 1; }
# shellcheck source=../bootstrap/config.example.env
. "$CONFIG_FILE"
# shellcheck source=../versions.env
. "$ROOT/infra/versions.env"
# shellcheck source=../bootstrap/secrets.example.env
. "$SECRETS_FILE"
export KUBECONFIG

command -v "$KUBECTL" >/dev/null 2>&1 || { echo "找不到 kubectl" >&2; exit 1; }
# release 安装包与 GitOps 清单固定这些命名空间；改名必须同步修改全部清单。
[ "$ARGO_NAMESPACE" = argo ] || { echo "当前安装包要求 ARGO_NAMESPACE=argo" >&2; exit 1; }
[ "$ARGO_EVENTS_NAMESPACE" = argo-events ] || { echo "当前安装包要求 ARGO_EVENTS_NAMESPACE=argo-events" >&2; exit 1; }
[ "$ARGOCD_NAMESPACE" = argocd ] || { echo "当前安装包要求 ARGOCD_NAMESPACE=argocd" >&2; exit 1; }
[ "$APP_NAMESPACE" = beer-shop ] || { echo "当前 GitOps 清单要求 APP_NAMESPACE=beer-shop" >&2; exit 1; }
[ "$INFRA_NAMESPACE" = infra ] || { echo "当前 GitOps 清单要求 INFRA_NAMESPACE=infra" >&2; exit 1; }
[ -f "$KUBECONFIG" ] || { echo "kubeconfig 不存在: $KUBECONFIG" >&2; exit 1; }
CONTEXT=$($KUBECTL config current-context)
case "$CONTEXT" in
  *eks*|*prod*|*production*)
    if [ "$ALLOW_NON_K3S" != 1 ]; then
      echo "当前 context 可能是生产集群: $CONTEXT；请改用 k3s kubeconfig" >&2
      exit 1
    fi
    ;;
esac
SERVER_VERSION=$($KUBECTL get --raw=/version)
case "$SERVER_VERSION" in
  *k3s*) ;;
  *)
    if [ "$ALLOW_NON_K3S" != 1 ]; then
      echo "服务端不是 k3s（$SERVER_VERSION）；确认目标后再继续" >&2
      exit 1
    fi
    ;;
esac

for REQUIRED in GITHUB_TOKEN GITHUB_WEBHOOK_SECRET POSTGRES_PASSWORD KRATOS_AUTH_JWT_SECRET KRATOS_SEED_ADMIN_PASSWORD KRATOS_SEED_DEMO_PASSWORD; do
  eval "VALUE=\${$REQUIRED:-}"
  case "$VALUE" in ""|replace-with-*|*change-me*) echo "请在 secrets.env 中设置 $REQUIRED" >&2; exit 1 ;; esac
done

TMP_DIR=$(mktemp -d)
trap 'rm -rf "$TMP_DIR"' EXIT INT TERM

apply_namespace() {
  $KUBECTL create namespace "$1" --dry-run=client -o yaml | $KUBECTL apply -f -
}
apply_secret() {
  NAMESPACE=$1
  NAME=$2
  FILE=$3
  $KUBECTL -n "$NAMESPACE" create secret generic "$NAME" --from-env-file="$FILE" \
    --dry-run=client -o yaml | $KUBECTL apply -f -
}
fetch_apply() {
  URL=$1
  OUTPUT=$2
  NAMESPACE=$3
  printf '获取并应用 %s\n' "$URL" >&2
  curl -fsSL "$URL" -o "$TMP_DIR/$OUTPUT"
  $KUBECTL -n "$NAMESPACE" apply --server-side --force-conflicts -f "$TMP_DIR/$OUTPUT"
}

apply_namespace "$ARGOCD_NAMESPACE"
apply_namespace "$ARGO_NAMESPACE"
apply_namespace "$ARGO_EVENTS_NAMESPACE"
apply_namespace "$APP_NAMESPACE"
apply_namespace "$INFRA_NAMESPACE"

# 应用只获得业务变量，CI 只获得 GitHub 凭据，避免一个 Secret 泄露全部权限。
# 键名必须与 environments/dev 的 secretKeyRef 完全一致。
printf 'postgres-password=%s\nauth-jwt-secret=%s\nseed-admin-password=%s\nseed-demo-password=%s\n' \
  "$POSTGRES_PASSWORD" "$KRATOS_AUTH_JWT_SECRET" "$KRATOS_SEED_ADMIN_PASSWORD" "$KRATOS_SEED_DEMO_PASSWORD" > "$TMP_DIR/app.env"
printf 'github-token=%s\ngithub-webhook-secret=%s\n' "$GITHUB_TOKEN" "$GITHUB_WEBHOOK_SECRET" > "$TMP_DIR/github.env"
apply_secret "$APP_NAMESPACE" beer-shop-secrets "$TMP_DIR/app.env"
apply_secret "$ARGO_NAMESPACE" beer-shop-ci-secrets "$TMP_DIR/github.env"
apply_secret "$ARGO_EVENTS_NAMESPACE" beer-shop-ci-secrets "$TMP_DIR/github.env"

fetch_apply "$ARGOCD_INSTALL_URL" argocd.yaml "$ARGOCD_NAMESPACE"
fetch_apply "$ARGO_WORKFLOWS_INSTALL_URL" workflows.yaml "$ARGO_NAMESPACE"
fetch_apply "$ARGO_EVENTS_INSTALL_URL" events.yaml "$ARGO_EVENTS_NAMESPACE"

$KUBECTL -n "$ARGOCD_NAMESPACE" rollout status deployment/argocd-server --timeout=600s
$KUBECTL -n "$ARGOCD_NAMESPACE" rollout status statefulset/argocd-application-controller --timeout=600s
$KUBECTL -n "$ARGO_NAMESPACE" rollout status deployment/workflow-controller --timeout=600s
$KUBECTL -n "$ARGO_NAMESPACE" rollout status deployment/argo-server --timeout=600s
$KUBECTL -n "$ARGO_EVENTS_NAMESPACE" rollout status deployment/controller-manager --timeout=600s

# root app-of-apps 接管平台、EventSource、Workflow 和应用环境。
$KUBECTL apply -f "$ROOT/infra/gitops/bootstrap/root-application.yaml"

if [ "$SKIP_BOOTSTRAP_BUILD" != 1 ]; then
  # 第一次使用全零 before，强制 API/Web 全量构建并生成首个可用 tag。
  $KUBECTL apply -f "$ROOT/infra/cicd/bootstrap-workflow.yaml"
  if ! $KUBECTL -n "$ARGO_NAMESPACE" wait --for=condition=Completed workflow --selector=app.kubernetes.io/name=beer-shop-bootstrap --timeout=7200s; then
    $KUBECTL -n "$ARGO_NAMESPACE" get pods -o wide
    $KUBECTL -n "$ARGO_NAMESPACE" logs -l app.kubernetes.io/name=beer-shop-bootstrap --tail=100
    exit 1
  fi
fi

if [ "$CONFIGURE_WEBHOOK" = 1 ]; then
  WEBHOOK_PUBLIC_URL=${WEBHOOK_PUBLIC_URL:?请设置 https webhook 地址}
  GITHUB_REPOSITORY=${GITHUB_REPOSITORY:-$GIT_REPOSITORY}
  export GITHUB_REPOSITORY GITHUB_WEBHOOK_SECRET WEBHOOK_PUBLIC_URL
  "$ROOT/infra/scripts/configure-webhook.sh"
fi

printf '\n初始化完成。\n'
printf 'ArgoCD: https://%s\n' "${ARGOCD_DOMAIN:-$APP_DOMAIN}"
printf '应用:   https://%s\n' "$APP_DOMAIN"
printf '查看状态: kubectl -n %s get applications\n' "$ARGOCD_NAMESPACE"
printf 'ArgoCD 初始管理员密码（仅首次安装生成）: kubectl -n %s get secret argocd-initial-admin-secret -o jsonpath={.data.password} | base64 -d\n' "$ARGOCD_NAMESPACE"
