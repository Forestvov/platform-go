#!/usr/bin/env bash
set -euo pipefail

DIR="${1:-services/auth/keys}"
mkdir -p "$DIR"

if [[ -f "$DIR/private.pem" ]]; then
  echo "keys already exist in $DIR"
  exit 0
fi

openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out "$DIR/private.pem"
openssl rsa -in "$DIR/private.pem" -pubout -out "$DIR/public.pem"

chmod 600 "$DIR/private.pem"
chmod 644 "$DIR/public.pem"
echo "generated keys in $DIR"