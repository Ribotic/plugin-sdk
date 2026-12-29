#!/bin/sh
# Prints the image of a tool in tools/Dockerfile: buildkit, sbom, binfmt or trivy.
set -eu
image="$(sed -n "s/^FROM \(.*\) AS $1\$/\1/p" "$(dirname "$0")/tools/Dockerfile")"
echo "${image:?there is no tool $1}"
