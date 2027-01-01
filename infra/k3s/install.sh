#!/bin/sh
# 在专用 Linux VM/裸机上安装单节点 k3s。不要在生产 EKS 所在机器执行。
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=../versions.env
. "$SCRIPT_DIR/../versions.env"
: "${K3S_VERSION:?请先在 versions.env 中设置 k3s 版本}"
if [ "$(id -u)" -ne 0 ]; then
  echo "请用 root 在专用 k3s 节点运行，或先阅读 infra/README.md" >&2
  exit 1
fi

install -D -m 0644 "$SCRIPT_DIR/registries.yaml" /etc/rancher/k3s/registries.yaml
export INSTALL_K3S_VERSION="$K3S_VERSION"
# 保留 k3s 默认 Traefik，应用 Ingress 可直接使用。
curl -sfL https://get.k3s.io | sh -s - --write-kubeconfig-mode=0644

printf '\n请使用以下 kubeconfig 继续：\nexport KUBECONFIG=/etc/rancher/k3s/k3s.yaml\n'
