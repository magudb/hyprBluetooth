#!/usr/bin/env bash
#
# Install the Bluetooth widget on Omarchy 4 (the Quickshell bar).
#
# Two halves:
#   1. the hyprBluetooth binary that the bar widget polls
#      ('hyprBluetooth waybar'), whose bare form is the device manager TUI
#      -- installed to ~/.local/bin
#   2. this repository as an Omarchy shell plugin (the manifest.json at the
#      repository root declares the bar widget)
#
# Usage:
#   ./install-omarchy.sh            build the binary, add the plugin from the
#                                   repository's git remote (falls back to the
#                                   upstream GitHub repository)
#   ./install-omarchy.sh --local    register this checkout itself as the plugin
#   ./install-omarchy.sh --url URL  build the binary here, add the plugin from URL
set -euo pipefail

cd "$(dirname -- "$0")"

plugin_id="magudb.bluetooth"
bin_name="hyprBluetooth"
plugin_dir="$HOME/.config/omarchy/plugins/$plugin_id"

repo_url="$(git remote get-url origin 2>/dev/null | sed -E 's#^git@github\.com:##; s#\.git$##' || true)"
[ -n "$repo_url" ] || repo_url="https://github.com/magudb/hyprBluetooth"

mode="git"
while [ $# -gt 0 ]; do
  case "$1" in
    --local) mode="local" ;;
    --url) shift; repo_url="${1:?--url takes a repository URL}" ;;
    -h|--help) sed -n '2,/^set -euo/p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "unknown argument: $1 (see --help)" >&2; exit 1 ;;
  esac
  shift
done

if ! command -v omarchy >/dev/null; then
  echo "error: the 'omarchy' CLI is not on PATH (is this an Omarchy 4 system?)" >&2
  exit 1
fi
if ! command -v go >/dev/null; then
  echo "error: 'go' is required to build $bin_name" >&2
  exit 1
fi
if ! command -v bluetoothctl >/dev/null; then
  echo "warning: 'bluetoothctl' is not on PATH; the widget will show an error state until BlueZ is installed" >&2
fi

echo "==> building $bin_name"
go build -o "$bin_name" .
install -Dm0755 "./$bin_name" "$HOME/.local/bin/$bin_name"
rm -f "./$bin_name"
case ":$PATH:" in
  *":$HOME/.local/bin:"*) ;;
  *) echo "warning: $HOME/.local/bin is not on PATH; the shell may not find $bin_name" >&2 ;;
esac

echo "==> registering the shell plugin ($plugin_id)"
if [ "$mode" = "local" ]; then
  mkdir -p "$(dirname "$plugin_dir")"
  rm -rf "$plugin_dir"
  cp -a . "$plugin_dir"
  rm -rf "$plugin_dir/.git"
  if command -v omarchy-shell >/dev/null; then
    omarchy-shell shell rescanPlugins || true
  fi
  omarchy plugin enable "$plugin_id"
else
  omarchy plugin add "$repo_url" --enable --yes
fi

cat <<EOF

Done. The widget lands in the bar's right section (the manifest's
defaultSection); drag it to move it. Inline overrides go in shell.json:

  { "id": "$plugin_id", "binary": "$bin_name", "interval": 10 }

If it does not appear: check 'omarchy plugin list', and that '$bin_name waybar'
runs from a plain login shell (it should print one JSON line).
EOF
