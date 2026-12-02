#!/usr/bin/env bash
# PC 优化版：pack/.output/desktop-release/。
set -euo pipefail
cd "$(dirname "$0")"
python pack/build.py --release "$@"
