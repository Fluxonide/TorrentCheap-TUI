#!/usr/bin/env bash
set -euo pipefail
tag=${1:?pass a release tag}
if [[ ! $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$ ]]; then
  echo "Expected v1.2.3 or v1.2.3-rc.1" >&2
  exit 1
fi

mkdir -p dist
assets=()
for os in linux darwin windows; do
  for arch in amd64 arm64; do
    file=torrentcheap-${os}-${arch}
    if [[ $os == windows ]]; then file+=.exe; fi
    echo "Building $file"
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -mod=readonly -trimpath \
      -ldflags="-s -w -X main.version=$tag" -o "dist/$file" ./cmd/torrentcheap
    assets+=("$file")
  done
done
cd dist
printf '%s\n' "$tag" > version.txt
sha256sum "${assets[@]}" > checksums.txt
