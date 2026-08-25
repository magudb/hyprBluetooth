// Output parsing for the Bluetooth bar widget.
//
// Kept Qt-free so the exact logic the widget uses can be unit tested under
// plain node (scripts/test-model.mjs) without a QML runtime.
//
// The companion binary (and the Waybar custom module it also feeds) prints
// waybar-style JSON: {"text": ..., "tooltip": ..., "class": ...} where
// class is one of "on" | "off" | "error" (see 'hyprBluetooth waybar'). A
// trailing newline or stray log noise must never break the bar, so mirror
// the shell's own command-module parsing: take the last non-empty line,
// try JSON, and fall back to rendering the output as plain text.

function parseOutput(raw) {
  var text = String(raw || "").trim()
  if (!text) return { ok: false, text: "", tooltip: "", active: false }

  var lines = text.split("\n")
  var last = ""
  for (var i = lines.length - 1; i >= 0; i--) {
    if (lines[i].trim()) {
      last = lines[i].trim()
      break
    }
  }

  try {
    var data = JSON.parse(last)
    if (typeof data !== "object" || data === null || Array.isArray(data))
      throw new Error("not an object")
    var klass = data.class != null ? data.class : data.alt || ""
    var classes = Array.isArray(klass) ? klass : [klass]
    var active = false
    for (var k = 0; k < classes.length; k++) {
      if (String(classes[k]) === "on") {
        active = true
        break
      }
    }
    return {
      ok: true,
      text: data.text != null && data.text !== "" ? String(data.text) : text,
      tooltip: data.tooltip ? String(data.tooltip) : "",
      active: active
    }
  } catch (e) {
    // Not waybar JSON (a plain-text error, an update notice, ...): show it
    // verbatim rather than dropping the slot.
    return { ok: true, text: text, tooltip: "", active: false }
  }
}
