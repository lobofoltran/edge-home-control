#!/bin/bash
set -e

echo "=== Edge Home Control | Install ==="

# Ensure root
if [ "$EUID" -ne 0 ]; then
  echo "Run as root"
  exit 1
fi

echo "[1/6] Updating system..."
apt update && apt upgrade -y

echo "[2/6] Installing base packages..."
apt install -y \
  curl \
  git \
  ca-certificates \
  gnupg \
  lsb-release \
  wireguard \
  jq

echo "[3/6] Installing Docker..."
if ! command -v docker >/dev/null; then
  curl -fsSL https://get.docker.com | sh
fi

echo "[4/6] Installing Docker Compose plugin..."
mkdir -p /usr/local/lib/docker/cli-plugins
curl -SL https://github.com/docker/compose/releases/download/v2.25.0/docker-compose-linux-aarch64 \
  -o /usr/local/lib/docker/cli-plugins/docker-compose
chmod +x /usr/local/lib/docker/cli-plugins/docker-compose

echo "[5/6] Creating edge user..."
if ! id edge >/dev/null 2>&1; then
  useradd -m -s /bin/bash edge
  usermod -aG docker edge
fi

echo "[6/6] Enabling services..."
systemctl enable docker

echo "=== Install completed. Reboot recommended. ==="
