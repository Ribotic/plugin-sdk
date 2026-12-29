#!/bin/sh
# Builds an image from the programs of a release of ribotic in the directory DIST.
#
# Usage: build.sh cli|cli-dev DIST [flags of docker buildx build]
#
# It needs GNU tar and, for cli-dev, Go.
set -eu
variant="$1" dist="$2"
shift 2
here="$(cd "$(dirname "$0")" && pwd)"
context="$(mktemp -d)"
trap 'rm -rf "$context"' EXIT
mkdir "$context/ribotic"
tar -C "$context" --mode=0777 --owner=0 --group=0 --mtime=@0 -cf "$context/home.tar" ribotic
for arch in amd64 arm64; do
  mkdir -p "$context/linux/$arch"
  cp "$dist/ribotic-linux-$arch" "$context/linux/$arch/ribotic"
  if [ "$variant" = cli-dev ]; then
    (cd "$here/.." && CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -ldflags "-s -w" \
      -o "$context/linux/$arch/ribotic-plugin" ./cmd/ribotic-plugin)
  fi
done
docker buildx build --file "$here/$variant/Dockerfile" "$@" "$context"
