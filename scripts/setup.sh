#!/bin/bash
set -e

PROJECT_ROOT="$(cd "$(dirname "$0")/.." && pwd)"

echo "=== Edge Home Control | Setup ==="

echo "[1/7] Starting Pi-hole..."
cd "$PROJECT_ROOT/infra/pihole"
docker compose up -d

echo "[2/7] Starting MQTT broker..."
cd "$PROJECT_ROOT/infra/mqtt"
docker compose up -d

echo "[3/7] Configuring Nginx..."
cp "$PROJECT_ROOT/infra/nginx/site.conf" /etc/nginx/sites-available/edge-home
ln -sf /etc/nginx/sites-available/edge-home /etc/nginx/sites-enabled/default
nginx -t
systemctl reload nginx

echo "[4/7] Installing backend service..."
cp "$PROJECT_ROOT/infra/systemd/edge-backend.service" /etc/systemd/system/
systemctl daemon-reexec
systemctl daemon-reload
systemctl enable edge-backend
systemctl restart edge-backend

echo "[5/7] Publishing frontend..."
mkdir -p /var/www/frontend
cp -r "$PROJECT_ROOT/frontend/dist/"* /var/www/frontend/

echo "[6/7] Enabling WireGuard..."
systemctl enable wg-quick@wg0
systemctl start wg-quick@wg0

echo "[7/7] Final checks..."
docker ps
systemctl status edge-backend --no-pager

echo "=== Setup completed successfully ==="
