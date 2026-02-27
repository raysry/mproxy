#!/usr/bin/env bash
# Optional: pre-provision certificates with certbot before starting mproxy.
# This is useful if you want to verify DNS is working before starting the proxy.
#
# Usage: ./scripts/init-certs.sh proxy.example.com admin@example.com

set -euo pipefail

DOMAIN="${1:?Usage: $0 <domain> <email>}"
EMAIL="${2:?Usage: $0 <domain> <email>}"
CERT_DIR="${3:-/etc/mproxy/certs}"

if ! command -v certbot &>/dev/null; then
    echo "certbot is not installed. Install it first:"
    echo "  apk add certbot   # Alpine"
    echo "  apt install certbot  # Debian/Ubuntu"
    exit 1
fi

certbot certonly \
    --standalone \
    --non-interactive \
    --agree-tos \
    --email "$EMAIL" \
    -d "$DOMAIN" \
    --cert-path "$CERT_DIR"

echo "Certificates provisioned for $DOMAIN in $CERT_DIR"
