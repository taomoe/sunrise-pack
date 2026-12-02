#!/usr/bin/env bash
# Build the optimized, publishable client into .release/.
set -euo pipefail
cd "$(dirname "$0")"
python pack/build.py --release "$@"
