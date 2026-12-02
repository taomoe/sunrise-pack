#!/usr/bin/env bash
# Android 包：默认 debug（pack/.output/debug.apk），加 --release 出 release.apk。
set -euo pipefail
cd "$(dirname "$0")"
python pack/build.py --android "$@"
