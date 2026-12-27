#!/usr/bin/env bash
# The same six stable asset names are used by the README and the web app.
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:-}
if [[ ! $version =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "Usage: scripts/release.sh vMAJOR.MINOR.PATCH" >&2
  exit 2
fi
out="$PWD/dist/$version"
mkdir -p "$out"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export CGO_ENABLED=0 COPYFILE_DISABLE=1
for os in darwin linux windows; do
  for arch in amd64 arm64; do
    name=ghost
    if [[ $os == windows ]]; then name=ghost.exe; fi
    echo "Building $version for $os/$arch"
    GOOS=$os GOARCH=$arch go build -mod=readonly -trimpath -buildvcs=false \
      -ldflags="-s -w -X main.version=$version" -o "$work/$name" ./cmd/ghost
    asset="ghost_${os}_${arch}"
    if [[ $os == windows ]]; then
      (cd "$work" && zip -q -X "$asset.zip" "$name")
    else
      (cd "$work" && tar -cf - "$name" | gzip -n > "$asset.tar.gz")
    fi
  done
done
cd "$work"
shasum -a 256 ghost_*.tar.gz ghost_*.zip > SHA256SUMS
shasum -a 256 -c SHA256SUMS
cp ghost_*.tar.gz ghost_*.zip SHA256SUMS "$out/"
