#!/bin/sh
# Run from the repository root with pyte, Pillow and DejaVu Sans Mono installed.
set -eu
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT HUP INT TERM
TZ=UTC WALLUX_CAPTURE_DIR="$tmp" go test -count=1 ./internal/tui -run '^TestCaptureReadme$'
python3 scripts/render-captures.py "$tmp" docs/screenshots
