#!/bin/sh
# The single verification entry point for people, agents and CI.
# Verifies zero-code hygiene, skill line budgets, frontmatter, and manifest version parity.
set -eu
unset CDPATH
cd "$(dirname -- "$0")/.."

python3 - <<'EOF'
import glob
import json
import os
import re
import subprocess
import sys

errors = []

go_files = [
    p for p in subprocess.check_output(
        ["git", "ls-files", "--cached", "--others", "--exclude-standard"], text=True
    ).splitlines()
    if p == "go.mod" or p.endswith(".go")
]
if go_files:
    errors.append(f"expected zero Go files in pure skill plugin, found: {go_files}")

def count_lines(path):
    with open(path, "rb") as f:
        b = f.read()
    n = b.count(b"\n")
    if b and not b.endswith(b"\n"):
        n += 1
    return n

limits = {
    "AGENTS.md": 80,
    "plugin/skills/assay-harness/SKILL.md": 80,
}
skills = sorted(glob.glob("plugin/skills/*/SKILL.md"))
if "plugin/skills/assay-harness/SKILL.md" not in skills:
    errors.append("missing core skill plugin/skills/assay-harness/SKILL.md")

for p in sorted(set(limits) | set(skills)):
    cap = limits.get(p, 50)
    n = count_lines(p)
    print(f"budget: {p}={n}/{cap}")
    if n > cap:
        errors.append(f"{p} lines = {n}, want <= {cap}")

retired_cli = re.compile(r"\b(?:go install\b|assay-harness\s+(?:verify|baseline|brief|review|version)\b)")
for s in skills:
    text = open(s, encoding="utf-8").read()
    if not re.match(r"^---\nname:\s*\S+\ndescription:\s*.+\n---\n", text):
        errors.append(f"{s}: missing valid YAML frontmatter (name + description)")
    m = retired_cli.search(text)
    if m:
        errors.append(f"{s}: stale retired CLI reference {m.group(0)!r}")

manifests = [
    "plugin/plugin.json",
    "plugin/.claude-plugin/plugin.json",
    "plugin/.codex-plugin/plugin.json",
]
versions = {}
for mpath in manifests:
    doc = json.load(open(mpath, encoding="utf-8"))
    ver = doc.get("version")
    if not ver:
        errors.append(f"{mpath}: missing version")
    versions[mpath] = ver

mp_claude = json.load(open(".claude-plugin/marketplace.json", encoding="utf-8"))
versions[".claude-plugin/marketplace.json:metadata"] = (mp_claude.get("metadata") or {}).get("version")
plugins_list = mp_claude.get("plugins") or []
versions[".claude-plugin/marketplace.json:plugins[0]"] = plugins_list[0].get("version") if plugins_list else None

json.load(open(".agents/plugins/marketplace.json", encoding="utf-8"))

unique_versions = set(versions.values())
if len(unique_versions) != 1 or None in unique_versions:
    errors.append(f"manifest version mismatch: {versions}")
else:
    print(f"version parity: {next(iter(unique_versions))} across {len(versions)} manifest entries")

if errors:
    for e in errors:
        sys.stderr.write(f"FAIL: {e}\n")
    sys.exit(1)
print("check: passed")
EOF
