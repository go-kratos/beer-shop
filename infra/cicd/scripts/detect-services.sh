#!/bin/sh
# 兼容入口：实际实现位于平台 Kustomize 根目录，供 ConfigMap 单源打包。
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
exec "$SCRIPT_DIR/../../gitops/platform/scripts/detect-services.sh" "$@"
