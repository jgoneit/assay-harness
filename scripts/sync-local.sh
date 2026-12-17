#!/bin/sh
# Sync the zero-code assay-harness skill plugin into the local agy plugin directory
# and remove any retired Go binary left in GOBIN or GOPATH/bin.
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repo_root"

remove_stale_bin() {
  bin_path=$1
  if [ -e "$bin_path" ] || [ -L "$bin_path" ]; then
    rm -f "$bin_path"
    printf 'removed retired binary -> %s\n' "$bin_path"
  fi
}

if [ -n "${GOBIN:-}" ]; then
  remove_stale_bin "$GOBIN/assay-harness"
fi

old_ifs=$IFS
IFS=:
for gp in ${GOPATH:-$HOME/go}; do
  [ -n "$gp" ] && remove_stale_bin "$gp/bin/assay-harness"
done
IFS=$old_ifs

agy_dir="${AGY_PLUGIN_DIR:-$HOME/.gemini/config/plugins/assay-harness}"
mkdir -p "$agy_dir"
rm -rf "$agy_dir/skills"
cp -R "$repo_root/plugin/." "$agy_dir/"
ver=$(python3 -c 'import json, sys; print(json.load(open(sys.argv[1], encoding="utf-8")).get("version", ""))' "$repo_root/plugin/plugin.json" 2>/dev/null || true)
printf 'synced agy plugin -> %s (v%s zero-code skills)\n' "$agy_dir" "${ver:-unknown}"
printf 'Note: after pushing to origin, update Claude/Codex marketplaces via their plugin update commands.\n'
