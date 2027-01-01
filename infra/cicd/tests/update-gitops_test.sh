#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../../.." && pwd)
SCRIPT="$ROOT/infra/cicd/scripts/update-gitops.sh"
TEST_ROOT=$(mktemp -d "${TMPDIR:-/tmp}/update-gitops-test.XXXXXX")
trap 'rm -rf "$TEST_ROOT"' 0
trap 'exit 1' HUP INT TERM

REMOTE="$TEST_ROOT/remote.git"
SOURCE="$TEST_ROOT/source"
REPO="$TEST_ROOT/work"
OUT="$TEST_ROOT/services.env"
IMAGES="$REPO/infra/gitops/environments/dev/images.yaml"

fail() { printf 'not ok - %s\n' "$*" >&2; exit 1; }
pass() { printf 'ok - %s\n' "$1"; }

# 用本地 bare 仓库模拟 GitHub，验证真实的 tag 修改和 push，而不是 mock 结果。
git init -q --bare "$REMOTE"
git --git-dir="$REMOTE" symbolic-ref HEAD refs/heads/main
git clone -q "$REMOTE" "$SOURCE"
mkdir -p "$SOURCE/infra/gitops/environments/dev"
cp "$ROOT/infra/gitops/environments/dev/images.yaml" "$SOURCE/infra/gitops/environments/dev/images.yaml"
git -C "$SOURCE" config user.name test
git -C "$SOURCE" config user.email test@example.invalid
git -C "$SOURCE" add .
git -C "$SOURCE" commit -q -m initial
git -C "$SOURCE" push -q origin HEAD:main
git clone -q --branch main "$REMOTE" "$REPO"

printf 'BUILD_API=true\nBUILD_WEB=false\nSERVICES="api"\nSELECTED_COUNT=1\n' > "$OUT"
GITHUB_TOKEN=dummy GITHUB_REPOSITORY=go-kratos/beer-shop GITOPS_PUSH_URL="$REMOTE" \
  "$SCRIPT" "$REPO" "$OUT" sha-abcdef123456 main
grep -q 'newTag: sha-abcdef123456' "$IMAGES" || fail 'api tag was not updated'
[ "$(git --git-dir="$REMOTE" log -1 --format=%s)" = 'chore(gitops): deploy sha-abcdef123456 [skip ci]' ] || fail 'bot commit was not pushed'
pass 'api tag update and push'

printf 'BUILD_API=true\nBUILD_WEB=true\nSERVICES="api web"\nSELECTED_COUNT=2\n' > "$OUT"
GITHUB_TOKEN=dummy GITHUB_REPOSITORY=go-kratos/beer-shop GITOPS_PUSH_URL="$REMOTE" \
  "$SCRIPT" "$REPO" "$OUT" sha-123456abcdef main
[ "$(git --git-dir="$REMOTE" log -1 --format=%s)" = 'chore(gitops): deploy sha-123456abcdef [skip ci]' ] || fail 'second bot commit was not pushed'
[ "$(awk '/name: beer-shop-web/{found=1} found && /newTag: sha-123456abcdef/{print "yes"; exit}' "$IMAGES")" = yes ] || fail 'web tag was not updated'
pass 'dual-service tag update and push'

BEFORE=$(git --git-dir="$REMOTE" rev-list --count HEAD)
printf 'BUILD_API=false\nBUILD_WEB=false\nSERVICES=""\nSELECTED_COUNT=0\n' > "$OUT"
GITHUB_TOKEN=dummy GITHUB_REPOSITORY=go-kratos/beer-shop GITOPS_PUSH_URL="$REMOTE" \
  "$SCRIPT" "$REPO" "$OUT" sha-123456abcdef main
AFTER=$(git --git-dir="$REMOTE" rev-list --count HEAD)
[ "$BEFORE" = "$AFTER" ] || fail 'empty selection created an unwanted commit'
pass 'empty selection is a no-op'

if GITHUB_TOKEN=dummy GITHUB_REPOSITORY=go-kratos/beer-shop GITOPS_DRY_RUN=1 \
  "$SCRIPT" "$REPO" "$OUT" invalid-tag main >/dev/null 2>&1; then
  fail 'invalid tag was accepted'
fi
pass 'invalid tag is rejected'

printf 'All update-gitops tests passed.\n'
