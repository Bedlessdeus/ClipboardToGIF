#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
output_dir="$root_dir/dist"

if ! command -v go >/dev/null 2>&1; then
    echo "Go is required to build Clipboard To GIF." >&2
    exit 1
fi

if ! command -v gcc >/dev/null 2>&1 || ! command -v pkg-config >/dev/null 2>&1; then
    echo "Linux builds require gcc and pkg-config." >&2
    exit 1
fi

if ! pkg-config --exists gtk+-3.0 ayatana-appindicator3-0.1; then
    echo "Missing GTK 3 or Ayatana AppIndicator development files." >&2
    echo "On Debian/Ubuntu, install: gcc libgtk-3-dev libayatana-appindicator3-dev pkg-config" >&2
    exit 1
fi

mkdir -p "$output_dir"
(
    cd "$root_dir"
    GOOS=linux CGO_ENABLED=1 go build -trimpath -o "$output_dir/clipboardtogif" .
)

echo "Built $output_dir/clipboardtogif"
