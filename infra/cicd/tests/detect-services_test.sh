#!/bin/sh

set -eu

TEST_DIR=$(CDPATH= cd -P "$(dirname "$0")" && pwd)
DETECT=$TEST_DIR/../scripts/detect-services.sh
TEST_ROOT=$(mktemp -d "${TMPDIR:-/tmp}/detect-services-test.XXXXXX")
trap 'rm -rf "$TEST_ROOT"' 0
trap 'exit 1' HUP INT TERM

REPO=$TEST_ROOT/repo
OUTPUT=$TEST_ROOT/output
EXPECTED_ENV=$TEST_ROOT/expected.env
EXPECTED_JSON=$TEST_ROOT/expected.json
TEST_COUNT=0

fail() {
    printf 'not ok - %s\n' "$*" >&2
    exit 1
}

pass() {
    TEST_COUNT=$((TEST_COUNT + 1))
    printf 'ok %s - %s\n' "$TEST_COUNT" "$1"
}

assert_selection() {
    assertion_label=$1
    assertion_api=$2
    assertion_web=$3
    assertion_services=$4
    assertion_count=$5

    {
        printf 'BUILD_API=%s\n' "$assertion_api"
        printf 'BUILD_WEB=%s\n' "$assertion_web"
        printf 'SERVICES="%s"\n' "$assertion_services"
        printf 'SELECTED_COUNT=%s\n' "$assertion_count"
    } >"$EXPECTED_ENV"

    case $assertion_services in
        '') assertion_json_services='[]' ;;
        api) assertion_json_services='["api"]' ;;
        web) assertion_json_services='["web"]' ;;
        'api web') assertion_json_services='["api", "web"]' ;;
    esac
    {
        printf '{\n'
        printf '  "api": %s,\n' "$assertion_api"
        printf '  "web": %s,\n' "$assertion_web"
        printf '  "services": %s,\n' "$assertion_json_services"
        printf '  "selectedCount": %s\n' "$assertion_count"
        printf '}\n'
    } >"$EXPECTED_JSON"

    if ! cmp -s "$EXPECTED_ENV" "$OUTPUT/services.env"; then
        diff -u "$EXPECTED_ENV" "$OUTPUT/services.env" >&2 || true
        fail "$assertion_label services.env"
    fi
    if ! cmp -s "$EXPECTED_JSON" "$OUTPUT/services.json"; then
        diff -u "$EXPECTED_JSON" "$OUTPUT/services.json" >&2 || true
        fail "$assertion_label services.json"
    fi

    # Also verify that services.env can be consumed directly by POSIX sh.
    (
        # shellcheck source=/dev/null
        . "$OUTPUT/services.env"
        [ "$BUILD_API" = "$assertion_api" ] &&
            [ "$BUILD_WEB" = "$assertion_web" ] &&
            [ "$SERVICES" = "$assertion_services" ] &&
            [ "$SELECTED_COUNT" = "$assertion_count" ]
    ) || fail "$assertion_label environment values"

    pass "$assertion_label"
}

check_diff() {
    check_label=$1
    check_before=$2
    check_after=$3
    check_api=$4
    check_web=$5
    check_services=$6
    check_count=$7

    "$DETECT" "$check_before" "$check_after" "$REPO" "$OUTPUT"
    assert_selection "$check_label" "$check_api" "$check_web" "$check_services" "$check_count"
}

commit_changes() {
    git -C "$REPO" add -A
    git -C "$REPO" commit -q -m "$1"
    previous=$current
    current=$(git -C "$REPO" rev-parse HEAD)
}

[ -x "$DETECT" ] || fail "detection script is not executable"
mkdir -p "$REPO"
git -C "$TEST_ROOT" init -q repo
git -C "$REPO" config user.name 'Detection Test'
git -C "$REPO" config user.email 'detection@example.invalid'

mkdir -p \
    "$REPO/cmd/server" \
    "$REPO/api/shop/v1" \
    "$REPO/internal/service" \
    "$REPO/pkg/auth" \
    "$REPO/configs" \
    "$REPO/deploy/build" \
    "$REPO/deploy/nginx" \
    "$REPO/web/src" \
    "$REPO/docs" \
    "$REPO/infra/cicd" \
    "$REPO/scripts" \
    "$REPO/.github/workflows"

for path in \
    cmd/server/main.go \
    api/shop/v1/shop.proto \
    internal/service/shop.go \
    pkg/auth/auth.go \
    configs/config.yaml \
    go.mod \
    go.sum \
    deploy/build/api.Dockerfile \
    deploy/build/web.Dockerfile \
    deploy/build/base.Dockerfile \
    deploy/nginx/default.conf \
    web/src/main.ts \
    .dockerignore \
    docs/guide.md \
    infra/cicd/README.md \
    scripts/smoke.mjs \
    README.md \
    .github/workflows/ci.yml \
    compose.yaml \
    root_deploy.yaml
do
    printf 'base\n' >"$REPO/$path"
done

git -C "$REPO" add -A
git -C "$REPO" commit -q -m 'base'
current=$(git -C "$REPO" rev-parse HEAD)
previous=$current

printf 'package main\n' >"$REPO/cmd/server/main.go"
commit_changes 'API only'
check_diff 'API-only change' "$previous" "$current" true false api 1

printf 'export const changed = true;\n' >"$REPO/web/src/main.ts"
commit_changes 'web only'
check_diff 'web-only change' "$previous" "$current" false true web 1

printf 'package auth\n' >"$REPO/pkg/auth/auth.go"
commit_changes 'shared backend package'
check_diff 'shared pkg change selects API' "$previous" "$current" true false api 1

printf 'web/node_modules\n' >"$REPO/.dockerignore"
commit_changes 'Docker ignore'
check_diff '.dockerignore selects both' "$previous" "$current" true true 'api web' 2

printf 'documentation only\n' >"$REPO/docs/guide.md"
commit_changes 'docs only'
check_diff 'docs-only change selects none' "$previous" "$current" false false '' 0

printf 'infra only\n' >"$REPO/infra/cicd/README.md"
printf 'local compose only\n' >"$REPO/compose.yaml"
printf 'void smoke();\n' >"$REPO/scripts/smoke.mjs"
printf 'readme only\n' >"$REPO/README.md"
printf 'workflow only\n' >"$REPO/.github/workflows/ci.yml"
commit_changes 'non-image files'
check_diff 'explicit non-image paths select none' "$previous" "$current" false false '' 0

printf 'shared build configuration\n' >"$REPO/deploy/build/base.Dockerfile"
commit_changes 'shared Docker build file'
check_diff 'shared deploy/build file selects both' "$previous" "$current" true true 'api web' 2

printf 'package service\n' >"$REPO/internal/service/shop.go"
printf 'export const dual = true;\n' >"$REPO/web/src/main.ts"
commit_changes 'both services'
check_diff 'dual-service change' "$previous" "$current" true true 'api web' 2

mkdir -p "$REPO/docs/renamed"
git -C "$REPO" mv cmd/server/main.go docs/renamed/main.go
commit_changes 'rename API source to docs'
check_diff 'rename considers old and new paths' "$previous" "$current" true false api 1

rm "$REPO/root_deploy.yaml"
commit_changes 'delete unknown deployment file'
check_diff 'unknown root deletion fails safe' "$previous" "$current" true true 'api web' 2

check_diff 'empty diff selects none' "$current" "$current" false false '' 0
check_diff 'all-zero before selects both' 0000000000000000000000000000000000000000 "$current" true true 'api web' 2
check_diff 'unreachable before selects both' force-pushed-before "$current" true true 'api web' 2

"$DETECT" --all "$current" "$REPO" "$OUTPUT"
assert_selection '--all selects both' true true 'api web' 2

if "$DETECT" HEAD not-a-revision "$REPO" "$OUTPUT" >/dev/null 2>&1; then
    fail 'invalid revision must fail'
fi
pass 'invalid revision fails'

if "$DETECT" HEAD HEAD "$TEST_ROOT/not-a-repository" "$OUTPUT" >/dev/null 2>&1; then
    fail 'invalid repository must fail'
fi
pass 'invalid repository fails'

printf '1..%s\n' "$TEST_COUNT"
printf 'All %s detect-services tests passed.\n' "$TEST_COUNT"
