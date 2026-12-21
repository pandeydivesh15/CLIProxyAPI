#!/usr/bin/env bash
#
# docker-build.sh - Linux/macOS Source Build Script
#
# Builds and runs the Docker container strictly from local source with version
# metadata injected at build time.

set -euo pipefail

if [[ "${1:-}" != "" ]]; then
  echo "Error: unknown option '${1}'."
  echo "Usage: ./docker-build.sh"
  exit 1
fi

echo "--- Building from Source and Running ---"

VERSION="$(git describe --tags --always --dirty)"
COMMIT="$(git rev-parse --short HEAD)"
BUILD_DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

echo "Building with the following info:"
echo "  Version: ${VERSION}"
echo "  Commit: ${COMMIT}"
echo "  Build Date: ${BUILD_DATE}"
echo "----------------------------------------"

export CLI_PROXY_IMAGE="cli-proxy-api:local"

echo "Building the Docker image..."
docker compose build \
  --build-arg VERSION="${VERSION}" \
  --build-arg COMMIT="${COMMIT}" \
  --build-arg BUILD_DATE="${BUILD_DATE}"

echo "Starting the services..."
docker compose up -d --remove-orphans --pull never

echo "Build complete. Services are starting."
echo "Run 'docker compose logs -f' to see the logs."
