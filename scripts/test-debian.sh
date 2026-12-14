#!/bin/sh
# Run with fakeroot from the repository root. Never use the host package database.
set -eu
if [ -z "${FAKEROOTKEY:-}" ]; then
  echo "Run fakeroot sh scripts/test-debian.sh after building the preview" >&2
  exit 2
fi
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT HUP INT TERM
root=$tmp/root
db=$root/var/lib/dpkg
mkdir -p "$db/updates" "$db/info" "$db/triggers" "$root/var/log"
touch "$db/status" "$db/available"
isolated_dpkg() {
  dpkg --root="$root" --admindir="$db" --log="$root/var/log/dpkg.log" --no-triggers "$@"
}
check_version() {
  package=$1
  binary=${package%.deb}
  expected=$(dpkg-deb --field "$package" Version)
  dpkg-deb --ctrl-tarfile "$package" > "$tmp/control.tar"
  tar -tf "$tmp/control.tar" > "$tmp/files"
  if grep -Ev '^\./(control)?$' "$tmp/files"; then
    echo "Unexpected package control files" >&2
    exit 1
  fi
  isolated_dpkg --install "$package"
  cmp "$root/usr/bin/wallux" "$binary"
  test "$("$root/usr/bin/wallux" version)" = "wallux $expected"
  "$root/usr/bin/wallux" help > "$tmp/help"
  test -s "$tmp/help"
}
arch=$(dpkg --print-architecture)
set -- "${1:-dist}"/wallux_*_linux_"$arch".deb
test "$#" = 1 && test -f "$1" || { echo "Expected one native Debian preview" >&2; exit 2; }
version=$(dpkg-deb --field "$1" Version)
check_version "$1"
# Change only the build version to exercise the package manager's upgrade path.
VERSION="$version+test1" sh scripts/package-linux.sh "$tmp/upgrade"
check_version "$tmp/upgrade"/wallux_*_linux_"$arch".deb
isolated_dpkg --remove wallux
test ! -e "$root/usr/bin/wallux"
echo "Isolated Debian install, upgrade and removal OK"
