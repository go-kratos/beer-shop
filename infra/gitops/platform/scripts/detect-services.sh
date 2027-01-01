#!/bin/sh

# Detect which container images need rebuilding between two Git revisions.
set -eu

usage() {
    printf 'Usage: %s <before> <after> <repo-dir> <output-dir>\n' "$0" >&2
    printf '       %s --all <after> <repo-dir> <output-dir>\n' "$0" >&2
}

error() {
    printf 'detect-services: %s\n' "$*" >&2
}

if [ "$#" -ne 4 ]; then
    usage
    exit 2
fi

build_all=false
if [ "$1" = "--all" ]; then
    after=$2
    repo_dir=$3
    output_dir=$4
    before=
    build_all=true
else
    before=$1
    after=$2
    repo_dir=$3
    output_dir=$4
fi

if [ -z "$after" ] || [ -z "$repo_dir" ] || [ -z "$output_dir" ]; then
    usage
    exit 2
fi

case $after in
    -*)
        error "invalid after revision: $after"
        exit 2
        ;;
esac

if ! git -C "$repo_dir" rev-parse --git-dir >/dev/null 2>&1; then
    error "not a Git repository: $repo_dir"
    exit 1
fi

if ! after_commit=$(git -C "$repo_dir" rev-parse --verify --end-of-options "${after}^{commit}" 2>/dev/null); then
    error "invalid after revision: $after"
    exit 1
fi

# A GitHub push's initial revision is all zeroes. Treat it like --all without
# walking history or trying to resolve a revision that does not exist.
if [ "$build_all" = false ]; then
    case $before in
        0000000000000000000000000000000000000000|0000000000000000000000000000000000000000000000000000000000000000)
            build_all=true
            ;;
        ''|-*)
            error "invalid before revision: $before"
            exit 2
            ;;
        *)
            # Force-pushes and shallow checkouts can leave the event's before
            # revision unavailable. Fail safe instead of skipping both images.
            if ! before_commit=$(git -C "$repo_dir" rev-parse --verify --end-of-options "${before}^{commit}" 2>/dev/null); then
                build_all=true
            fi
            ;;
    esac
fi

if ! mkdir -p "$output_dir"; then
    error "cannot create output directory: $output_dir"
    exit 1
fi

tmp_env=$output_dir/.services.env.$$
tmp_json=$output_dir/.services.json.$$
tmp_diff=$output_dir/.services.diff.$$
trap 'rm -f "$tmp_env" "$tmp_json" "$tmp_diff"' 0
trap 'exit 1' HUP INT TERM

build_api=false
build_web=false

if [ "$build_all" = true ]; then
    build_api=true
    build_web=true
else
    if ! git -c core.quotePath=false -C "$repo_dir" diff \
        --name-only --no-renames --no-ext-diff \
        "$before_commit" "$after_commit" -- >"$tmp_diff"; then
        error "cannot diff revisions: $before $after"
        exit 1
    fi

    while IFS= read -r path; do
        [ -n "$path" ] || continue
        case $path in
            cmd/*|api/*|internal/*|pkg/*|configs/*|go.mod|go.sum|deploy/build/api.Dockerfile)
                build_api=true
                ;;
            web/*|deploy/build/web.Dockerfile|deploy/nginx/*)
                build_web=true
                ;;
            .dockerignore|deploy/build/*)
                build_api=true
                build_web=true
                ;;
            infra/*|docs/*|scripts/smoke.mjs|README|README.md|.github/workflows/ci.yml|compose.yaml)
                # These files do not contribute to either container image.
                ;;
            *)
                # Unknown code and deployment paths fail safe: never skip a
                # potentially required image build. This also covers deletes.
                build_api=true
                build_web=true
                ;;
        esac
    done <"$tmp_diff"
fi

services=
selected_count=0
if [ "$build_api" = true ]; then
    services=api
    selected_count=1
fi
if [ "$build_web" = true ]; then
    services="${services:+$services }web"
    selected_count=$((selected_count + 1))
fi

case $services in
    '') json_services='[]' ;;
    api) json_services='["api"]' ;;
    web) json_services='["web"]' ;;
    'api web') json_services='["api", "web"]' ;;
esac

{
    printf 'BUILD_API=%s\n' "$build_api"
    printf 'BUILD_WEB=%s\n' "$build_web"
    printf 'SERVICES="%s"\n' "$services"
    printf 'SELECTED_COUNT=%s\n' "$selected_count"
} >"$tmp_env"

{
    printf '{\n'
    printf '  "api": %s,\n' "$build_api"
    printf '  "web": %s,\n' "$build_web"
    printf '  "services": %s,\n' "$json_services"
    printf '  "selectedCount": %s\n' "$selected_count"
    printf '}\n'
} >"$tmp_json"

mv "$tmp_env" "$output_dir/services.env"
mv "$tmp_json" "$output_dir/services.json"
