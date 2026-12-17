#!/bin/sh
# Install the local assay-harness binary and sync plugin skills into local host directories.
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo_root"

go install ./cmd/assay-harness

agy_dir="${AGY_PLUGIN_DIR:-$HOME/.gemini/config/plugins/assay-harness}"
if [ -d "$agy_dir" ]; then
  rm -rf "$agy_dir/skills"
  cp -R "$repo_root/plugin/." "$agy_dir/"
  printf 'synced agy plugin -> %s\n' "$agy_dir"
fi

if command -v assay-harness >/dev/null 2>&1; then
  assay-harness version
fi
printf 'Note: after pushing to origin, update Claude/Codex marketplaces via their plugin update commands.\n'
