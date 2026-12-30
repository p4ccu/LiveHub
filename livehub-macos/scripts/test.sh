#!/usr/bin/env bash
#
# Runs the Swift Testing suite in livehub-macos.
# Command Line Tools-only installs lack XCTest and need the Testing.framework
# search path; full Xcode installs can run plain `swift test`.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

CLT_FRAMEWORKS="/Library/Developer/CommandLineTools/Library/Developer/Frameworks"
XCCODE_DEV="$(xcode-select -p 2>/dev/null || true)"

if [[ "$XCCODE_DEV" != *Xcode.app* ]] && [[ -d "$CLT_FRAMEWORKS/Testing.framework" ]]; then
    exec swift test \
        -Xswiftc -F -Xswiftc "$CLT_FRAMEWORKS" \
        -Xlinker -F -Xlinker "$CLT_FRAMEWORKS" "$@"
fi

exec swift test "$@"
