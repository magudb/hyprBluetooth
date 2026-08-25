import QtQuick
import Quickshell
import Quickshell.Io
import qs.Commons
import qs.Ui
import "BluetoothModel.js" as BluetoothModel

// Bluetooth bar widget.
//
// The heavy lifting lives in the hyprBluetooth binary, which this widget
// polls every few seconds: 'hyprBluetooth waybar' prints the same
// waybar-style JSON ({"text", "tooltip", "class"}) the bar's command
// module would render, and the bare binary is the interactive device
// manager TUI. Keeping the formatting in one place means the Waybar and
// Omarchy bars always agree.
//
// A missing binary (or a Bluetooth stack that cannot be read) does not
// leave a broken slot: after a few consecutive failed polls the widget
// hides itself and slows the polling, so it comes back on its own once
// the binary is installed or the adapter state can be read again.
BarWidget {
  id: root

  // Last good reading. Deliberately kept across failures: the label is the
  // state that was true the last time the adapter answered.
  property string displayText: ""
  property string tooltipText: ""
  property bool active: false

  // Consecutive failed polls. A poll that never started (binary not found)
  // counts the same as one that exited non-zero.
  property int failStreak: 0
  readonly property int maxFailStreak: 3
  readonly property bool healthy: root.failStreak === 0

  // Whether the current (or last) poll actually started. QProcess reports a
  // missing binary as FailedToStart: running drops with no exited() signal,
  // so without this flag that failure would be invisible.
  property bool sawStart: false

  // Poll interval in seconds, like the Waybar module it replaces; clamped so
  // a misconfigured shell.json cannot turn the shell into a process spawner.
  readonly property real pollMs:
    Math.max(1, Number(root.setting("interval", 10)) || 10) * 1000

  function binaryName() {
    return String(root.setting("binary", "hyprBluetooth")).trim()
  }

  function launcherName() {
    return String(root.setting("launcher", "omarchy-launch-or-focus-tui")).trim()
  }

  // Contract-safe: the bar may call refresh() and close() on any widget.
  function refresh() {
    var binary = root.binaryName()
    if (!binary || proc.running) return
    proc.command = [binary, "waybar"]
    proc.running = true
  }

  function close() {}

  function applyOutput(raw) {
    var data = BluetoothModel.parseOutput(raw)
    if (!data.ok) return
    root.displayText = data.text
    root.tooltipText = data.tooltip
    root.active = data.active
  }

  // The TUI is the bare binary (no subcommand) and needs a real terminal, so
  // a click hands off to the shell's TUI launcher, which opens a floating
  // terminal (or focuses the one already running the manager) instead of
  // exec'ing it headless.
  function openTui() {
    if (!root.bar) return
    root.bar.run(root.launcherName() + " " + Util.shellQuote(root.binaryName()))
  }

  visible: root.displayText !== "" && root.failStreak < root.maxFailStreak
  implicitWidth: button.implicitWidth
  implicitHeight: button.implicitHeight

  Process {
    id: proc
    onRunningChanged: {
      if (running) {
        root.sawStart = true
        stallTimer.restart()
        return
      }
      stallTimer.stop()
      // The FailedToStart path: running dropped without the process ever
      // starting, so this poll never ran at all.
      if (!root.sawStart) root.failStreak += 1
      root.sawStart = false
    }
    onExited: function(exitCode) {
      if (exitCode === 0) root.failStreak = 0
      else root.failStreak += 1
    }
    stdout: StdioCollector {
      waitForEnd: true
      onStreamFinished: root.applyOutput(text)
    }
  }

  Timer {
    id: pollTimer
    interval: root.healthy ? root.pollMs : Math.max(30000, root.pollMs)
    running: true
    repeat: true
    triggeredOnStart: true
    onTriggered: root.refresh()
  }

  // A hung poll (wedged bluetoothctl) would block every later tick, since a
  // running process cannot be re-exec'd. Give up on one that overstays.
  Timer {
    id: stallTimer
    interval: 5000
    onTriggered: {
      root.failStreak += 1
      proc.running = false
      pollTimer.restart()
    }
  }

  WidgetButton {
    id: button
    anchors.fill: parent
    bar: root.bar
    text: root.displayText
    tooltipText: root.tooltipText
    active: root.active
    onPressed: function(pressButton) {
      if (pressButton === Qt.LeftButton) root.openTui()
    }
  }
}
