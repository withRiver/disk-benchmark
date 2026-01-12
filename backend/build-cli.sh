#!/bin/bash
# Build script for disk-benchmark CLI
# Usage: ./build-cli.sh [output-name]

set -e

OUTPUT_NAME="${1:-disk-benchmark}"
VERSION="${VERSION:-1.0.0}"
BUILD_DATE=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
GO_VERSION=$(go version | awk '{print $3}')

echo "Building disk-benchmark CLI..."
echo "  Version: $VERSION"
echo "  Build Date: $BUILD_DATE"
echo "  Go Version: $GO_VERSION"

# Build with optimizations
go build \
    -ldflags="-s -w -X main.Version=$VERSION -X main.BuildDate=$BUILD_DATE -X main.GoVersion=$GO_VERSION" \
    -o "$OUTPUT_NAME" \
    ./cmd/cli

# Check binary size
SIZE=$(stat -c%s "$OUTPUT_NAME" 2>/dev/null || stat -f%z "$OUTPUT_NAME")
SIZE_MB=$(echo "scale=2; $SIZE / 1024 / 1024" | bc)

echo ""
echo "Build complete: $OUTPUT_NAME"
echo "Binary size: ${SIZE_MB}MB"

# Verify size target (<20MB)
if (( $(echo "$SIZE_MB < 20" | bc -l) )); then
    echo "✓ Size target met (<20MB)"
else
    echo "⚠ Warning: Binary exceeds 20MB target"
fi
