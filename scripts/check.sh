#!/bin/sh
# The single verification entry point for people, agents and CI.
# Verifies zero-code hygiene, skill line budgets, YAML frontmatter, and manifest version parity.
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

tracked = subprocess.check_output(
    ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard"]
).decode("utf-8", errors="surrogateescape").split("\0")
go_files = [
    p for p in tracked
    if p and (os.path.basename(p) in {"go.mod", "go.sum", "go.work"} or p.endswith(".go"))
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

def validate_frontmatter(path, text):
    lines = text.splitlines()
    if not lines or lines[0] != "---":
        return "missing opening YAML frontmatter delimiter"
    try:
        end_idx = lines.index("---", 1)
    except ValueError:
        return "missing closing YAML frontmatter delimiter"
    fm_lines = lines[1:end_idx]
    fm_raw = "\n".join(fm_lines)
    try:
        import yaml  # type: ignore
    except ImportError:
        yaml = None
    if yaml is not None:
        try:
            parsed = yaml.safe_load(fm_raw)
        except Exception as exc:
            return f"invalid YAML frontmatter: {exc}"
        if not isinstance(parsed, dict) or not str(parsed.get("name") or "").strip() or not str(parsed.get("description") or "").strip():
            return "YAML frontmatter must define non-empty name and description"
        return None
    fields = {}
    for line in fm_lines:
        if not line.strip() or line.lstrip().startswith("#"):
            continue
        m = re.match(r"^([A-Za-z0-9_-]+):[ \t]+(.+)$", line)
        if not m:
            return f"invalid single-line YAML frontmatter entry: {line!r}"
        key, val = m.group(1), m.group(2).strip()
        if (val.startswith('"') and val.endswith('"') and len(val) >= 2) or (
            val.startswith("'") and val.endswith("'") and len(val) >= 2
        ):
            inner = val[1:-1].strip()
        else:
            if ": " in val or val.endswith(":"):
                return f"unquoted colon in YAML scalar for {key!r}; wrap value in quotes"
            inner = val
        if not inner:
            return f"empty YAML frontmatter value for {key!r}"
        fields[key] = inner
    if not fields.get("name") or not fields.get("description"):
        return "YAML frontmatter must define non-empty name and description"
    return None

limits = {
    "AGENTS.md": 80,
    "plugin/skills/assay-harness/SKILL.md": 80,
    "plugin/skills/frame/SKILL.md": 35,
}
skills = sorted(glob.glob("plugin/skills/*/SKILL.md"))
if "plugin/skills/assay-harness/SKILL.md" not in skills:
    errors.append("missing core skill plugin/skills/assay-harness/SKILL.md")

for p in sorted(set(limits) | set(skills)):
    if not os.path.exists(p):
        errors.append(f"missing required file {p}")
        continue
    cap = limits.get(p, 50)
    n = count_lines(p)
    print(f"budget: {p}={n}/{cap}")
    if n > cap:
        errors.append(f"{p} lines = {n}, want <= {cap}")

retired_cli = re.compile(r"\b(?:go install\b|assay-harness\s+(?:verify|baseline|brief|review|version)\b)")
for s in skills:
    text = open(s, encoding="utf-8").read()
    fm_err = validate_frontmatter(s, text)
    if fm_err:
        errors.append(f"{s}: {fm_err}")
    m = retired_cli.search(text)
    if m:
        errors.append(f"{s}: stale retired CLI reference {m.group(0)!r}")

hangul = re.compile(r"[\u1100-\u11FF\u3131-\u318E\uAC00-\uD7A3]")
for eng_path in ["AGENTS.md", "REVIEW.md", *skills]:
    if os.path.exists(eng_path) and hangul.search(open(eng_path, encoding="utf-8").read()):
        errors.append(f"{eng_path}: must stay language-neutral English (found Hangul characters)")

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
