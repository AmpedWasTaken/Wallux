#!/bin/sh
# Build preview artifacts only. Never install packages or publish releases.
set -eu
out=${1:-dist}
revision=$(git rev-parse --short=12 HEAD)
version=${VERSION:-0~dev+git$revision}
case "$version" in
  [!0-9]*|*[!0-9a-zA-Z.+~]*) echo "Invalid package version" >&2; exit 2 ;;
esac
export SOURCE_DATE_EPOCH=${SOURCE_DATE_EPOCH:-$(git log -1 --format=%ct)}
export CGO_ENABLED=0 GOOS=linux
mkdir -p "$out"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT HUP INT TERM
for arch in amd64 arm64; do
  name=wallux_${version}_linux_${arch}
  GOARCH="$arch" go build -trimpath -buildvcs=false -ldflags "-s -w -buildid= -X main.version=$version" -o "$out/$name" ./cmd/wallux
  root="$tmp/$arch"
  mkdir -p "$root/DEBIAN" "$root/usr/bin"
  install -m 0755 "$out/$name" "$root/usr/bin/wallux"
  cat > "$root/DEBIAN/control" <<CONTROL
Package: wallux
Version: $version
Architecture: $arch
Maintainer: Wallux contributors
Section: admin
Priority: optional
Suggests: nftables, iptables
Description: Linux firewall inspection and monitoring workbench (preview)
CONTROL
  dpkg-deb --root-owner-group --build "$root" "$out/$name.deb"
  test "$(dpkg-deb --field "$out/$name.deb" Architecture)" = "$arch"
done
(
  cd "$out"
  sha256sum "wallux_${version}_linux_amd64" "wallux_${version}_linux_arm64" "wallux_${version}_linux_amd64.deb" "wallux_${version}_linux_arm64.deb" > SHA256SUMS
  sha256sum -c SHA256SUMS
)
