# HyprBluetooth

A terminal-based Bluetooth device manager built with Go and Bubble Tea,
designed for Linux systems and Hyprland users — plus a status widget for your
bar.

The bar widget works with **Waybar** (as a custom JSON module) and with
**Omarchy 4**'s Quickshell bar (as a shell plugin — see below — or as a
built-in `command` module, no plugin required).

## Features

- 🔵 **Interactive TUI**: Beautiful terminal interface with mouse and keyboard support
- 📱 **Device Management**: Scan, pair, connect, and disconnect Bluetooth devices
- ⚡ **Real-time Status**: Live updates of device connection states
- 🎛️ **Bluetooth Control**: Enable/disable Bluetooth adapter
- 📊 **Bar Widget**: One-line JSON status output for Waybar and the Omarchy 4 Quickshell bar — adapter state, connected-device count, and a tooltip with every known device
- 🖱️ **Mouse Support**: Full mouse interaction including scrolling and clicking
- ⌨️ **Keyboard Navigation**: Vim-style navigation keys

## Screenshots

```
┌─────────────────────────────────────────────────┐
│ HyprBluetooth - Bluetooth Device Manager        │
│ 🔵 Bluetooth: ON                                │
│                                                 │
│ > ● WH-1000XM4 (00:11:22:33:44:55)             │
│   ◐ Magic Mouse (66:77:88:99:AA:BB)            │
│   ○ Unknown Device (CC:DD:EE:FF:00:11)         │
│                                                 │
│ Controls:                                       │
│   ↑/k, ↓/j: Navigate  Enter/Space: Connect     │
│   s: Scan  r: Refresh  p: Pair  d: Disconnect  │
│   e: Enable/Disable Bluetooth  q: Quit         │
│                                                 │
│ Status: ● Connected  ◐ Paired  ○ Unpaired      │
└─────────────────────────────────────────────────┘
```

## Prerequisites

- Linux system with BlueZ stack
- `bluetoothctl` command available
- Go 1.24+ (for building from source)
- For the bar widget: a bar that can run custom modules — **Waybar** or the **Omarchy 4** Quickshell bar

### Installing Dependencies

**Arch Linux:**
```bash
sudo pacman -S bluez bluez-utils
sudo systemctl enable --now bluetooth
```

**Ubuntu/Debian:**
```bash
sudo apt install bluetooth bluez bluez-tools
sudo systemctl enable --now bluetooth
```

**Fedora:**
```bash
sudo dnf install bluez bluez-tools
sudo systemctl enable --now bluetooth
```

## Installation

### From Release (Recommended)

Download the latest release for your architecture:

```bash
# For AMD64
curl -LO https://github.com/magudb/hyprBluetooth/releases/latest/download/hyprBluetooth_linux_amd64.tar.gz
tar -xzf hyprBluetooth_linux_amd64.tar.gz
sudo mv hyprBluetooth /usr/local/bin/

# For ARM64
curl -LO https://github.com/magudb/hyprBluetooth/releases/latest/download/hyprBluetooth_linux_arm64.tar.gz
tar -xzf hyprBluetooth_linux_arm64.tar.gz
sudo mv hyprBluetooth /usr/local/bin/
```

### From Source

```bash
git clone https://github.com/magudb/hyprBluetooth.git
cd hyprBluetooth
go build -o hyprBluetooth .
sudo mv hyprBluetooth /usr/local/bin/
```

## Omarchy 4 (Quickshell bar)

Omarchy 4 replaced Waybar with the Quickshell-based `omarchy-shell` bar. This
repository is an **Omarchy shell plugin**: the `manifest.json` at the
repository root declares a bar widget that polls the binary and opens the TUI
on click — the same behavior as the Waybar module.

### Install

```bash
git clone https://github.com/magudb/hyprBluetooth.git
cd hyprBluetooth
./install-omarchy.sh
```

The script builds the binary into `~/.local/bin` (which must be on the
shell's PATH) and registers this repository as the `magudb.bluetooth` plugin:

- `./install-omarchy.sh` — adds the plugin from the git remote (or upstream)
- `./install-omarchy.sh --local` — registers this checkout itself
- `./install-omarchy.sh --url <repo>` — build here, add the plugin from another repo

Or do it by hand:

```bash
go build -o hyprBluetooth .
install -Dm0755 ./hyprBluetooth ~/.local/bin/
omarchy plugin add https://github.com/magudb/hyprBluetooth --enable --yes
```

After enabling, the widget appears in the bar's right section. Drag it to
reorder it.

### Widget settings

The widget polls `hyprBluetooth waybar` on an interval and opens the device
manager TUI (the bare `hyprBluetooth` binary) through the shell's TUI
launcher. All of it can be overridden inline in `~/.config/omarchy/shell.json`
(see `omarchy-shell.example.json` for the full layout):

```json
{ "id": "magudb.bluetooth", "binary": "hyprBluetooth", "interval": 10 }
```

| Setting    | Default                         | Meaning                                        |
|------------|---------------------------------|------------------------------------------------|
| `binary`   | `hyprBluetooth`                   | Executable to poll (and to run on click)       |
| `interval` | `10`                            | Poll interval in seconds (minimum 1)           |
| `launcher` | `omarchy-launch-or-focus-tui`   | Launcher used to open the TUI in a terminal    |

While the binary is missing or failing, the widget hides itself after a few
failed polls and keeps retrying more slowly, so it reappears on its own once
`hyprBluetooth` is installed and `bluetoothctl` is reachable.

### Alternative: no plugin (built-in command module)

If you would rather not register a plugin, the Omarchy bar also understands
plain waybar-style command modules — `hyprBluetooth waybar` is a drop-in for
that:

```json
{
  "id": "bluetooth",
  "type": "command",
  "exec": "hyprBluetooth waybar",
  "interval": 10,
  "onClick": "omarchy-launch-or-focus-tui hyprBluetooth"
}
```

Put this under `bar.layout.<section>` in `shell.json`. The only difference
from the plugin: you manage the module entry in `shell.json` yourself, and
there is no inline per-widget settings UI.

### Troubleshooting

- **Widget not in the bar**: check `omarchy plugin list` (the plugin must be
  enabled) and that `hyprBluetooth waybar` runs from a plain login shell —
  it should print one JSON line. After copying the plugin in manually, run
  `omarchy-shell shell rescanPlugins`.
- **Widget appears then disappears**: the poll is failing; run
  `hyprBluetooth waybar` by hand and read the tooltip / stderr (no
  `bluetoothctl`, no permission, ...).

## Waybar

### Waybar Configuration

Add the following module to your Waybar configuration
(`~/.config/waybar/config`, the full file is in
`waybar-config-example.json`):

```json
{
    "modules-right": ["custom/bluetooth", "pulseaudio", "network", "battery"],

    "custom/bluetooth": {
        "format": "{}",
        "return-type": "json",
        "exec": "hyprBluetooth waybar",
        "interval": 10,
        "on-click": "hyprBluetooth",
        "tooltip": true
    }
}
```

### Waybar Styling

The widget emits the CSS classes `on`, `off`, and `error`. Matching
colors (the full file is in `waybar-style-example.css`):

```css
#custom-bluetooth.on { color: #04B575; }    /* adapter on */
#custom-bluetooth.off { color: #626262; }   /* adapter off */
#custom-bluetooth.error { color: #FF5F56; } /* state unreadable */
```

## Command line usage

```bash
# Launch the interactive device manager (the TUI)
hyprBluetooth

# Print one bar status line (JSON) for Waybar / the Omarchy bar, then exit
hyprBluetooth waybar

# Show help
hyprBluetooth --help
```

### TUI Controls

When you click the widget or run `hyprBluetooth`, an interactive terminal
interface opens:

| Key | Action |
|-----|--------|
| `↑/k` | Move cursor up |
| `↓/j` | Move cursor down |
| `Enter/Space` | Connect/disconnect selected device |
| `s` | Scan for new devices |
| `r` | Refresh device list |
| `p` | Pair selected device |
| `d` | Disconnect selected device |
| `e` | Enable/disable Bluetooth adapter |
| `Ctrl+r` | Full refresh (devices + Bluetooth status) |
| `q/Ctrl+c` | Quit application |

**Mouse support**: scroll wheel navigates the list, left click selects a
device, all keyboard actions work with the mouse.

**Device status indicators**: `●` connected, `◐` paired, `○` unpaired.

## Widget Output

The bar label is the Bluetooth Nerd Font glyph (`U+F030`,
`nf-mdi_bluetooth`):

- **Adapter on, nothing connected**: the glyph alone
- **Adapter on, devices connected**: the glyph plus the connected count (e.g. `2`)
- **Adapter off**: the glyph alone, CSS class `off`
- **State unreadable**: the glyph alone, CSS class `error`, reason in the tooltip

The JSON line (the `class` is one of `on`, `off`, `error`):

```json
{"text":"󰂰 2","tooltip":"Bluetooth: on\n\nConnected:\n  ● WH-1000XM4 (00:11:22:33:44:55)\n\nPaired:\n  ◐ Magic Mouse (66:77:88:99:AA:BB)\nClick to open the device manager","class":"on"}
```

The tooltip lists every known device in three sorted sections — **Connected**,
**Paired**, **Other** — followed by the click hint.

## Configuration

hyprBluetooth works out of the box with no configuration required. It uses the
system's BlueZ stack through `bluetoothctl` commands; the bar widget's
settings are the per-widget overrides described above.

## Integration with Hyprland

You can bind hyprBluetooth to a key combination in your Hyprland config:

```conf
# ~/.config/hypr/hyprland.conf
bind = SUPER, B, exec, hyprBluetooth
```

Or create a floating window rule:

```conf
windowrule = float, ^(hyprBluetooth)$
windowrule = size 800 600, ^(hyprBluetooth)$
windowrule = center, ^(hyprBluetooth)$
```

## Troubleshooting

### Bluetooth service not running
```bash
sudo systemctl start bluetooth
sudo systemctl enable bluetooth
```

### Permission issues
Make sure your user is in the bluetooth group:
```bash
sudo usermod -a -G bluetooth $USER
# Log out and log back in
```

### Command not found
Ensure `bluetoothctl` is installed and in your PATH:
```bash
which bluetoothctl
```

### Device won't connect
1. Try unpairing and re-pairing the device
2. Make sure the device is in pairing mode
3. Check if the device is already connected to another system

## Development

### Building

```bash
go mod download
go build -o hyprBluetooth .
```

### Running Tests

```bash
# Go tests (TUI model + bar output)
go test ./...

# Linting
golangci-lint run

# Check formatting
gofmt -s -l .

# Omarchy plugin manifest validation (mirrors the shell's rules)
bash scripts/validate-manifest.sh

# Bar widget output-parsing tests (node, no QML runtime needed)
node scripts/test-model.mjs
```

The Omarchy plugin code lives in `omarchy-plugin/`; `BluetoothModel.js` is
deliberately Qt-free so its parsing logic is unit testable under node.

### Continuous Integration

GitHub Actions (`.github/workflows/ci.yml`) runs three jobs on every push to
`master` and on all pull requests:

- **Lint** – `gofmt -s`, `golangci-lint`, `shellcheck` (install and
  validation scripts), `node --check` for the plugin JS, manifest
  validation, and a JSON syntax check of the root-level `.json` files.
- **Test** – `go vet`, the Go test suite, the node plugin-model tests, a
  full build, and a `--help` smoke test of the binary.
- **Package Omarchy plugin** – builds a
  `magudb.bluetooth-v<version>.tar.gz` source tarball (manifest, plugin,
  shell example, install script, README) plus a `sha256` checksum, uploaded
  as workflow artifacts.

The full Quickshell bar-widget contract tests cannot run in CI (they need a
live Wayland compositor), so the plugin's parsing logic is covered by the node
tests and the QML is validated by the shell at load time.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests and linting
5. Submit a pull request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) TUI framework
- Styled with [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- Inspired by the need for a simple Bluetooth manager for tiling window managers

## Related Projects

- [bluetuith](https://github.com/darkhz/bluetuith) - Another TUI Bluetooth manager
- [blueman](https://github.com/blueman-project/blueman) - GTK+ Bluetooth manager
- [blueberry](https://github.com/linuxmint/blueberry) - Linux Mint's Bluetooth configuration tool
