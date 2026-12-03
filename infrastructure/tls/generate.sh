#!/bin/sh
set -eu

dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)

openssl req -x509 -newkey rsa:2048 -nodes \
  -keyout "$dir/local.key" \
  -out "$dir/local.crt" \
  -days 365 \
  -subj "/CN=localhost" \
  -addext "subjectAltName=DNS:localhost,IP:127.0.0.1"

echo "generated $dir/local.crt and $dir/local.key"
