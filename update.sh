#!/usr/bin/env bash
# Update the game source checkout in .src/ to the latest official commit.
set -euo pipefail
cd "$(dirname "$0")"

SRC="$(pwd)/.src"
REMOTE="${SUNRISE_REMOTE:-https://github.com/sunrise-org/sunrise.git}"
DEPTH="${SUNRISE_DEPTH:-1}"

if [[ ! -d "$SRC/.git" ]]; then
    echo "cloning $REMOTE (depth=$DEPTH) into .src"
    git clone --depth="$DEPTH" --branch main "$REMOTE" "$SRC"
else
    if [[ -z "$(git -C "$SRC" remote get-url origin 2>/dev/null || true)" ]]; then
        git -C "$SRC" remote add origin "$REMOTE"
    fi

    branch="$(git -C "$SRC" symbolic-ref --short refs/remotes/origin/HEAD 2>/dev/null || true)"
    branch="${branch#origin/}"
    branch="${branch:-main}"

    echo "fetching origin/$branch (depth=$DEPTH)"
    git -C "$SRC" fetch --depth="$DEPTH" origin "$branch"
    git -C "$SRC" reset --hard FETCH_HEAD
    # Keep target/ and other ignored caches; drop build-injected tracked/untracked files.
    git -C "$SRC" clean -fd
fi

echo "source revision: $(git -C "$SRC" rev-parse HEAD)"
git -C "$SRC" log -1 --oneline
