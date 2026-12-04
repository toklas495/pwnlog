#!/bin/sh
# Cross-compile pwnlog into dist/. Usage: VERSION=1.0.0 sh scripts/build.sh
set -eu

VERSION="${VERSION:-dev}"
LDFLAGS="-s -w -X github.com/toklas495/pwnlog/internal/cli.version=${VERSION}"

mkdir -p dist
for t in windows/amd64 linux/amd64 linux/arm64 darwin/arm64 darwin/amd64; do
  os="${t%/*}"
  arch="${t#*/}"
  out="dist/pwnlog-${os}-${arch}"
  [ "$os" = "windows" ] && out="${out}.exe"
  echo "building ${out}"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
    go build -trimpath -ldflags "$LDFLAGS" -o "$out" .
done
echo "done: dist/"
ls -l dist/
