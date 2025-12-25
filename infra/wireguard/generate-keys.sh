#!/bin/bash

set -e

OUTPUT_DIR="./keys"
mkdir -p $OUTPUT_DIR

echo "Generating WireGuard server keys..."
wg genkey | tee $OUTPUT_DIR/server_private.key | wg pubkey > $OUTPUT_DIR/server_public.key

echo "Generating WireGuard client keys..."
wg genkey | tee $OUTPUT_DIR/client_private.key | wg pubkey > $OUTPUT_DIR/client_public.key

echo "Keys generated in $OUTPUT_DIR"
