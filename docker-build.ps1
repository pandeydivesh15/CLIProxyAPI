# docker-build.ps1 - Windows PowerShell Source Build Script
#
# Builds and runs the Docker container strictly from local source with version
# metadata injected at build time.

$ErrorActionPreference = "Stop"

Write-Host "--- Building from Source and Running ---"

$VERSION = (git describe --tags --always --dirty)
$COMMIT  = (git rev-parse --short HEAD)
$BUILD_DATE = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")

Write-Host "Building with the following info:"
Write-Host "  Version: $VERSION"
Write-Host "  Commit: $COMMIT"
Write-Host "  Build Date: $BUILD_DATE"
Write-Host "----------------------------------------"

$env:CLI_PROXY_IMAGE = "cli-proxy-api:local"

Write-Host "Building the Docker image..."
docker compose build --build-arg VERSION=$VERSION --build-arg COMMIT=$COMMIT --build-arg BUILD_DATE=$BUILD_DATE

Write-Host "Starting the services..."
docker compose up -d --remove-orphans --pull never

Write-Host "Build complete. Services are starting."
Write-Host "Run 'docker compose logs -f' to see the logs."