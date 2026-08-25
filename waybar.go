package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Status classes emitted in waybar mode. The Waybar CSS and the Omarchy 4
// (Quickshell) bar widget both key off these.
const (
	classOn    = "on"
	classOff   = "off"
	classError = "error"
)

// waybarGlyph is the Bluetooth Nerd Font icon (nf-mdi_bluetooth) shown in
// the bar.
const waybarGlyph = "\U0000F030" // 󰂰

// waybarTooltipFooter is the last line of every bar tooltip.
const waybarTooltipFooter = "Click to open the device manager"

// waybarOutput is the one-line JSON contract shared by the Waybar custom
// module and the Omarchy 4 (Quickshell) bar widget:
//
//	{"text":"󰂰 2","tooltip":"...","class":"on"}
type waybarOutput struct {
	Text    string `json:"text"`
	Tooltip string `json:"tooltip"`
	Class   string `json:"class"`
}

// runWaybarMode prints one waybar JSON line describing the Bluetooth state
// and exits. It is meant to be polled by a bar, so stdout stays clean
// (diagnostics go to stderr) and it exits 0 whenever a state can be
// rendered, including error states — the bar renders those rather than
// dropping the slot.
func runWaybarMode() {
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()

	output := queryWaybarStatus(ctx)
	enc := json.NewEncoder(os.Stdout)
	if err := enc.Encode(output); err != nil {
		fmt.Fprintf(os.Stderr, "hyprBluetooth: failed to encode bar output: %v\n", err)
		os.Exit(1)
	}
}

// queryWaybarStatus gathers the adapter and device state and renders the
// bar output. It is separated from runWaybarMode so tests can drive it
// with the bluetoothctl seams mocked.
func queryWaybarStatus(ctx context.Context) waybarOutput {
	var statusErr error
	enabled, err := isBluetoothEnabled(ctx)
	if err != nil {
		statusErr = err
		enabled = false
	}

	var devices []BluetoothDevice
	var devicesErr error
	if statusErr == nil && enabled {
		devices, devicesErr = getDevices(ctx)
	}

	return buildWaybarOutput(enabled, devices, statusErr, devicesErr)
}

// buildWaybarOutput renders the bar label, tooltip, and status class.
// statusErr is a failure reading the adapter state itself (no bluetoothctl,
// no permission, ...); devicesErr is a failure listing devices while the
// adapter is known to be on — the bar still reports the on state and
// carries that error in the tooltip.
func buildWaybarOutput(enabled bool, devices []BluetoothDevice, statusErr, devicesErr error) waybarOutput {
	if statusErr != nil {
		return waybarOutput{
			Text:    waybarGlyph,
			Tooltip: "Bluetooth status unavailable: " + statusErr.Error() + "\n" + waybarTooltipFooter,
			Class:   classError,
		}
	}
	if !enabled {
		return waybarOutput{
			Text:    waybarGlyph,
			Tooltip: "Bluetooth is off\n" + waybarTooltipFooter,
			Class:   classOff,
		}
	}

	connected := 0
	for _, d := range devices {
		if d.Connected {
			connected++
		}
	}

	text := waybarGlyph
	if connected > 0 {
		text += " " + strconv.Itoa(connected)
	}

	return waybarOutput{
		Text:    text,
		Tooltip: buildWaybarTooltip(devices, devicesErr),
		Class:   classOn,
	}
}

// buildWaybarTooltip renders the hover tooltip for an on adapter.
func buildWaybarTooltip(devices []BluetoothDevice, devicesErr error) string {
	var b strings.Builder
	if devicesErr != nil {
		b.WriteString("Bluetooth is on\n")
		b.WriteString(devicesErr.Error())
	} else if len(devices) == 0 {
		b.WriteString("Bluetooth is on - no known devices")
	} else {
		sections := []struct {
			title string
			glyph string
			list  []BluetoothDevice
		}{
			{title: "Connected", glyph: "●", list: filterDevices(devices, func(d BluetoothDevice) bool { return d.Connected })},
			{title: "Paired", glyph: "◐", list: filterDevices(devices, func(d BluetoothDevice) bool { return !d.Connected && d.Paired })},
			{title: "Other", glyph: "○", list: filterDevices(devices, func(d BluetoothDevice) bool { return !d.Connected && !d.Paired })},
		}

		b.WriteString("Bluetooth: on")
		for _, s := range sections {
			if len(s.list) == 0 {
				continue
			}
			sort.Slice(s.list, func(i, j int) bool {
				return deviceLabel(s.list[i]) < deviceLabel(s.list[j])
			})
			b.WriteString("\n\n")
			b.WriteString(s.title)
			b.WriteString(":\n")
			for _, d := range s.list {
				fmt.Fprintf(&b, "\n  %s %s (%s)", s.glyph, deviceLabel(d), d.MAC)
			}
		}
	}
	b.WriteString("\n" + waybarTooltipFooter)
	return b.String()
}

// filterDevices returns the devices for which keep is true, in input order.
func filterDevices(all []BluetoothDevice, keep func(BluetoothDevice) bool) []BluetoothDevice {
	out := make([]BluetoothDevice, 0, len(all))
	for _, d := range all {
		if keep(d) {
			out = append(out, d)
		}
	}
	return out
}

// deviceLabel is the human-readable device name, falling back to the MAC.
func deviceLabel(d BluetoothDevice) string {
	if d.Name != "" {
		return d.Name
	}
	return d.MAC
}
