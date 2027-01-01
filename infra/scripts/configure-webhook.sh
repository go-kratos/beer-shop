#!/bin/sh
# 使用 GitHub CLI 创建或更新 main push webhook，不输出任何秘密。
set -eu

: "${GITHUB_REPOSITORY:?需要 owner/repository}"
: "${WEBHOOK_PUBLIC_URL:?需要公网 https URL，例如 https://webhook.example.com/push}"
: "${GITHUB_WEBHOOK_SECRET:?需要随机 webhook secret}"
command -v gh >/dev/null 2>&1 || { echo "需要 GitHub CLI: https://cli.github.com" >&2; exit 1; }
gh auth status >/dev/null 2>&1

case "$WEBHOOK_PUBLIC_URL" in
  https://*/push) ;;
  *) echo "WEBHOOK_PUBLIC_URL 必须是 https 且以 /push 结尾" >&2; exit 64 ;;
esac

EXISTING_ID=$(gh api "repos/$GITHUB_REPOSITORY/hooks" --paginate \
  --jq ".[] | select(.config.url == \"$WEBHOOK_PUBLIC_URL\") | .id" | head -n 1)
if [ -n "$EXISTING_ID" ]; then
  gh api --method PATCH "repos/$GITHUB_REPOSITORY/hooks/$EXISTING_ID" \
    -F active=true -F 'events[]=push' \
    -F "config.url=$WEBHOOK_PUBLIC_URL" -F config.content_type=json \
    -F "config.secret=$GITHUB_WEBHOOK_SECRET" >/dev/null
  echo "已更新 webhook: $WEBHOOK_PUBLIC_URL"
else
  gh api --method POST "repos/$GITHUB_REPOSITORY/hooks" \
    -F name=web -F active=true -F 'events[]=push' \
    -F "config.url=$WEBHOOK_PUBLIC_URL" -F config.content_type=json \
    -F "config.secret=$GITHUB_WEBHOOK_SECRET" >/dev/null
  echo "已创建 webhook: $WEBHOOK_PUBLIC_URL"
fi
