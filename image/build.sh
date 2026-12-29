#!/bin/sh
# Builds the image of ribotic from the programs of a release in the directory DIST.
#
# Usage: build.sh DIST [flags of docker buildx build]
set -eu
dist="$1"
shift
context="$(mktemp -d)"
trap 'rm -rf "$context"' EXIT
mkdir "$context/home"
for arch in amd64 arm64; do
  mkdir -p "$context/linux/$arch"
  cp "$dist/ribotic-linux-$arch" "$context/linux/$arch/ribotic"
done
docker buildx build --file "$(dirname "$0")/Dockerfile" "$@" "$context"
