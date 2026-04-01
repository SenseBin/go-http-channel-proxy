#!/bin/bash
set -e

# HTTPS CONNECT Proxy Gateway - Build Script
# 交叉编译为 Linux AMD64 静态二进制

echo "Building go-http-channel-proxy for linux/amd64..."

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -v -x -a -installsuffix cgo \
    -ldflags "-s -w" \
    -o ./app-linux \
    ./cmd/main.go

echo ""
echo "Build complete: ./app-linux"
echo "Size: $(ls -lh ./app-linux 2>/dev/null | awk '{print $5}')"
