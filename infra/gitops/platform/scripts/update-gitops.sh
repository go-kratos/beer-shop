#!/bin/sh
# 将本次成功构建的镜像标签回写到 GitOps 仓库。
# 仅在 CI 的临时 checkout 中运行；令牌只用于 push，不写入 remote 配置或日志。
set -eu

if [ "$#" -ne 4 ]; then
  echo "用法: $0 <repo-dir> <services.env> <image-tag> <branch>" >&2
  exit 64
fi

REPO_DIR=$1
SERVICES_FILE=$2
IMAGE_TAG=$3
BRANCH=$4

: "${GITHUB_TOKEN:?需要只写当前仓库的 GitHub token}"
: "${GITHUB_REPOSITORY:?需要 owner/repository 格式的仓库名}"

if [ ! -d "$REPO_DIR/.git" ] || [ ! -f "$SERVICES_FILE" ]; then
  echo "Git 仓库或服务分析文件不存在" >&2
  exit 65
fi

# shellcheck source=/dev/null
. "$SERVICES_FILE"
case "$IMAGE_TAG" in
  sha-[0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f]) ;;
  *) echo "镜像 tag 必须是 sha-<12位小写提交哈希>" >&2; exit 65 ;;
esac
if [ "${SELECTED_COUNT:-0}" = "0" ]; then
  echo "没有镜像变更，跳过 GitOps 更新"
  exit 0
fi

# 构建已经结束，切回目标分支最新状态，避免在旧提交上覆盖他人的 GitOps 变更。
git -C "$REPO_DIR" fetch --quiet origin "$BRANCH"
git -C "$REPO_DIR" checkout --quiet "$BRANCH"
git -C "$REPO_DIR" merge --ff-only --quiet "origin/$BRANCH"
IMAGES_FILE="$REPO_DIR/infra/gitops/environments/dev/images.yaml"
if [ ! -f "$IMAGES_FILE" ]; then
  echo "找不到 GitOps 镜像文件: $IMAGES_FILE" >&2
  exit 66
fi

for SERVICE in $SERVICES; do
  case "$SERVICE" in api|web) ;; *) echo "未知服务: $SERVICE" >&2; exit 65 ;; esac
  IMAGE="beer-shop-$SERVICE"
  awk -v image="$IMAGE" -v tag="$IMAGE_TAG" '
    $0 ~ "^  name: " image "$" { in_image=1; print; next }
    in_image && $0 ~ /^  newTag:/ {
      sub(/newTag:.*/, "newTag: " tag)
      in_image=0
      print
      next
    }
    { print }
  ' "$IMAGES_FILE" > "$IMAGES_FILE.tmp"
  if ! awk -v image="$IMAGE" -v tag="$IMAGE_TAG" '
    $0 ~ "^  name: " image "$" { in_image=1 }
    in_image && $0 ~ "^  newTag: " tag "$" { found=1 }
    END { exit found ? 0 : 1 }
  ' "$IMAGES_FILE.tmp"; then
    echo "未能更新 $IMAGE 的镜像 tag" >&2
    rm -f "$IMAGES_FILE.tmp"
    exit 67
  fi
  mv "$IMAGES_FILE.tmp" "$IMAGES_FILE"
done

if git -C "$REPO_DIR" diff --quiet -- infra/gitops/environments/dev/images.yaml; then
  echo "GitOps tag 未发生变化，无需提交"
  exit 0
fi

git -C "$REPO_DIR" config user.name "beer-shop-ci[bot]"
git -C "$REPO_DIR" config user.email "beer-shop-ci[bot]@users.noreply.github.com"
git -C "$REPO_DIR" add -- infra/gitops/environments/dev/images.yaml
git -C "$REPO_DIR" commit --quiet -m "chore(gitops): deploy $IMAGE_TAG [skip ci]"
if [ "${GITOPS_DRY_RUN:-0}" = "1" ]; then
  echo "dry-run：已完成本地 GitOps 提交，跳过 push"
  exit 0
fi
# 不在日志或 remote 配置中保留凭据。
PUSH_URL=${GITOPS_PUSH_URL:-"https://x-access-token:${GITHUB_TOKEN}@github.com/${GITHUB_REPOSITORY}.git"}
git -C "$REPO_DIR" push --quiet "$PUSH_URL" "$BRANCH:$BRANCH"
echo "已更新并推送 $IMAGE_TAG，服务: $SERVICES"
