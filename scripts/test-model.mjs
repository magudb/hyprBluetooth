// Node unit tests for omarchy-plugin/BluetoothModel.js.
//
// The model file is deliberately Qt-free so the exact parsing the bar widget
// performs runs here unmodified under plain node — no QML runtime needed.
import { readFileSync } from "node:fs"
import { fileURLToPath } from "node:url"
import path from "node:path"

const here = path.dirname(fileURLToPath(import.meta.url))
const src = readFileSync(
  path.join(here, "..", "omarchy-plugin", "BluetoothModel.js"),
  "utf8"
)
const BluetoothModel = new Function(src + "\nreturn { parseOutput: parseOutput };")()

let failures = 0
function check(name, actual, expected) {
  const a = JSON.stringify(actual)
  const e = JSON.stringify(expected)
  if (a === e) {
    console.log("ok - " + name)
  } else {
    failures++
    console.error("FAIL - " + name + "\n  expected: " + e + "\n  actual:   " + a)
  }
}

// The normal case: one waybar JSON line with a trailing newline. The class
// set is "on" | "off" | "error"; only "on" lights the widget up.
check(
  "parses waybar JSON (adapter on, no connected devices)",
  BluetoothModel.parseOutput(
    JSON.stringify({
      text: "\uF030",
      tooltip: "Bluetooth: on\n\nOther:\n\n  ○ WFR05 (14:18:C3:89:53:BD)\nClick to open the device manager",
      class: "on"
    }) + "\n"
  ),
  {
    ok: true,
    text: "\uF030",
    tooltip: "Bluetooth: on\n\nOther:\n\n  ○ WFR05 (14:18:C3:89:53:BD)\nClick to open the device manager",
    active: true
  }
)

// Log noise on earlier lines must not break parsing: last line wins.
check(
  "last line wins",
  BluetoothModel.parseOutput(
    "log noise\n" + JSON.stringify({ text: "x", tooltip: "t", class: "on" })
  ),
  { ok: true, text: "x", tooltip: "t", active: true }
)

// class is a string in the Go widget; waybar also accepts an array.
check(
  "active class as array",
  BluetoothModel.parseOutput(JSON.stringify({ text: "x", class: ["dim", "on"] })),
  { ok: true, text: "x", tooltip: "", active: true }
)

// waybar-style alt class is treated the same as class.
check(
  "alt class",
  BluetoothModel.parseOutput(JSON.stringify({ text: "x", alt: "on" })),
  { ok: true, text: "x", tooltip: "", active: true }
)

// "off" and "error" render but stay dimmed.
check(
  "off class is not active",
  BluetoothModel.parseOutput(JSON.stringify({ text: "x", class: "off" })),
  { ok: true, text: "x", tooltip: "", active: false }
)
check(
  "error class is not active",
  BluetoothModel.parseOutput(JSON.stringify({ text: "x", class: "error" })),
  { ok: true, text: "x", tooltip: "", active: false }
)

// Non-JSON output (a plain-text error message) renders verbatim.
check(
  "plain text fallback",
  BluetoothModel.parseOutput("bluetoothctl not found"),
  { ok: true, text: "bluetoothctl not found", tooltip: "", active: false }
)

// A JSON object without "text" falls back to the raw output.
check(
  "missing text falls back to raw",
  BluetoothModel.parseOutput(JSON.stringify({ tooltip: "only" })),
  {
    ok: true,
    text: JSON.stringify({ tooltip: "only" }),
    tooltip: "only",
    active: false
  }
)

// Empty / null input: nothing to show.
check("empty input", BluetoothModel.parseOutput(""), {
  ok: false,
  text: "",
  tooltip: "",
  active: false
})
check("null input", BluetoothModel.parseOutput(null), {
  ok: false,
  text: "",
  tooltip: "",
  active: false
})

if (failures) {
  console.error(failures + " test(s) failed")
  process.exit(1)
}
console.log("all BluetoothModel tests passed")
