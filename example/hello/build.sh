#!/bin/sh
# Builds the example for every platform, into dist/ of the directory it is run in.
set -eu
mkdir -p dist
for target in linux/amd64 linux/arm64 darwin/arm64 windows/amd64; do
  os="${target%/*}" arch="${target#*/}" ext=""
  if [ "$os" = windows ]; then ext=.exe; fi
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "-s -w" \
    -o "dist/ribotic-hello-$os-$arch$ext" ./example/hello
done
