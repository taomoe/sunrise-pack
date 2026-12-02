#!/usr/bin/env bash
# 调用 pack 内的统一构建流程。
set -euo pipefail
cd "$(dirname "$0")"
python pack/build.py "$@"
