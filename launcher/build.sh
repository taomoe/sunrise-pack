#!/usr/bin/env bash
# Builds 启动器.exe into the MineRust release folder next to .minerust.
#
#   ./build.sh                 # windows/amd64
#   ./build.sh linux/amd64     # another platform
#
# Extra flags go to `mygo build`. No installer, no disk image, no archive.
set -euo pipefail

root="$(cd "$(dirname "$0")" && pwd)"
cd "$root"

platform="windows/amd64"
if [ $# -gt 0 ] && [[ "$1" != -* ]]; then
    platform="$1"
    shift
fi

out="$(cd "$root/.." && pwd)/.release"
staging="$root/.build/.staging"
rm -rf "$root/.build"
mkdir -p "$out" "$staging"

echo "Building $platform into $out/启动器.exe"
cd "$root/src"
go tool mygo build -o "$staging" -platform "$platform" -skip-installer -skip-dmg "$@"

built="$(find "$staging" -maxdepth 2 -type f -name '*.exe' | head -1)"
if [ -z "$built" ]; then
    echo "mygo build wrote no exe into $staging" >&2
    exit 1
fi

mv "$built" "$out/启动器.exe"
rm -rf "$root/.build"

echo
echo "Done: $out/启动器.exe ($(du -h "$out/启动器.exe" | cut -f1))"
