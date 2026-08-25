#!/usr/bin/env bash
#
# Validate manifest.json against the Omarchy shell's plugin rules (see
# shell/services/PluginRegistry.qml#validateManifest in the Omarchy 4
# repository), so CI catches what 'omarchy plugin validate' would catch on a
# real install. Also syntax-checks the example JSON shipped in the repo.
set -euo pipefail

cd "$(dirname -- "$0")/.."

python3 - <<'PY'
import json
import os
import sys

errors = []

def load(path):
    with open(path, encoding="utf-8") as f:
        return json.load(f)

try:
    manifest = load("manifest.json")
except Exception as e:
    print("manifest.json: cannot parse: " + str(e), file=sys.stderr)
    sys.exit(1)

if not isinstance(manifest, dict):
    print("manifest.json: top level must be an object", file=sys.stderr)
    sys.exit(1)

if manifest.get("schemaVersion") != 1:
    errors.append("schemaVersion must be 1")

for key in ("id", "name", "version", "kinds", "entryPoints"):
    if key not in manifest:
        errors.append("missing required field: " + key)

plugin_id = str(manifest.get("id", ""))
if not plugin_id:
    errors.append("id must be a non-empty string")
else:
    if "/" in plugin_id:
        errors.append("id must not contain '/'")
    if ".." in plugin_id:
        errors.append("id must not contain '..'")
    if plugin_id.startswith("/"):
        errors.append("id must not start with '/'")
    if plugin_id.startswith("omarchy."):
        errors.append("id namespace 'omarchy.' is reserved for built-ins")

kinds = manifest.get("kinds")
if "kinds" in manifest and (not isinstance(kinds, list) or len(kinds) == 0):
    errors.append("kinds must be a non-empty array")

allowed_kinds = {"bar-widget", "panel", "overlay", "menu", "service", "bar"}
if isinstance(kinds, list):
    for kind in kinds:
        if kind not in allowed_kinds:
            errors.append("unknown kind: " + str(kind))

entry_points = manifest.get("entryPoints")
if "entryPoints" in manifest:
    if not isinstance(entry_points, dict) or not entry_points:
        errors.append("entryPoints must be a non-empty object")
    else:
        for kind, path in entry_points.items():
            p = str(path)
            parts = p.split("/")
            if not p or p.startswith("/") or ".." in parts:
                errors.append("unsafe entry point for kind '" + kind + "': " + p)
            elif not os.path.isfile(p):
                errors.append("entry point for kind '" + kind + "' does not exist: " + p)

meta = manifest.get("barWidget")
if isinstance(meta, dict):
    section = meta.get("defaultSection")
    if section is not None and section not in ("left", "center", "right"):
        errors.append("invalid barWidget.defaultSection: " + str(section))
    defaults = meta.get("defaults")
    if defaults is not None and not isinstance(defaults, dict):
        errors.append("barWidget.defaults must be an object")
    schema = meta.get("schema")
    if schema is not None:
        if not isinstance(schema, list):
            errors.append("barWidget.schema must be an array")
        else:
            for field in schema:
                if not isinstance(field, dict) or "key" not in field or "type" not in field:
                    errors.append("barWidget.schema entry needs key and type: " + str(field))

# The example shell.json must at least parse.
for sample in ("omarchy-shell.example.json",):
    if os.path.exists(sample):
        try:
            load(sample)
        except Exception as e:
            errors.append(sample + ": cannot parse: " + str(e))

if errors:
    for e in errors:
        print("manifest.json: " + e, file=sys.stderr)
    sys.exit(1)

print("manifest.json: OK (id: " + plugin_id + ", kinds: " + ", ".join(kinds) + ")")
PY