#!/bin/sh
# Sync the zero-code assay-harness skill plugin into the local agy plugin directory
# and remove any retired Go binary left in GOPATH/bin.
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo_root"

stale_bin="${GOPATH:-$HOME/go}/bin/assay-harness"
if [ -e "$stale_bin" ]; then
  rm -f "$stale_bin"
  printf 'removed retired binary -> %s\n' "$stale_bin"
fi

agy_dir="${AGY_PLUGIN_DIR:-$HOME/.gemini/config/plugins/assay-harness}"
mkdir -p "$agy_dir"
rm -rf "$agy_dir/skills"
cp -R "$repo_root/plugin/." "$agy_dir/"
printf 'synced agy plugin -> %s (v0.3.0 zero-code skills)\n' "$agy_dir"
printf 'Note: after pushing to origin, update Claude/Codex marketplaces via their plugin update commands.\n'
