package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const (
	testMACOther         = "22:33:44:55:66:77"
	testNameHeadphones   = "WH-1000XM4"
	testNameMouse        = "Magic Mouse"
	testTooltipOff       = "Bluetooth is off\n" + waybarTooltipFooter
	testTooltipNoDevices = "Bluetooth is on - no known devices\n" + waybarTooltipFooter
)

func TestBuildWaybarOutputStatusError(t *testing.T) {
	out := buildWaybarOutput(false, nil, errors.New("bluetoothctl not found"), nil)
	if out.Class != classError {
		t.Errorf("Class = %q, want %q", out.Class, classError)
	}
	if out.Text != waybarGlyph {
		t.Errorf("Text = %q, want %q", out.Text, waybarGlyph)
	}
	if !strings.Contains(out.Tooltip, "bluetoothctl not found") {
		t.Errorf("Tooltip = %q, want it to contain the error", out.Tooltip)
	}
	if !strings.HasSuffix(out.Tooltip, waybarTooltipFooter) {
		t.Errorf("Tooltip = %q, want it to end with %q", out.Tooltip, waybarTooltipFooter)
	}
}

func TestBuildWaybarOutputOff(t *testing.T) {
	out := buildWaybarOutput(false, nil, nil, nil)
	if out.Class != classOff {
		t.Errorf("Class = %q, want %q", out.Class, classOff)
	}
	if out.Text != waybarGlyph {
		t.Errorf("Text = %q, want %q", out.Text, waybarGlyph)
	}
	if out.Tooltip != testTooltipOff {
		t.Errorf("Tooltip = %q, want %q", out.Tooltip, testTooltipOff)
	}
}

func TestBuildWaybarOutputOnNoDevices(t *testing.T) {
	out := buildWaybarOutput(true, nil, nil, nil)
	if out.Class != classOn {
		t.Errorf("Class = %q, want %q", out.Class, classOn)
	}
	if out.Text != waybarGlyph {
		t.Errorf("Text = %q, want %q", out.Text, waybarGlyph)
	}
	if out.Tooltip != testTooltipNoDevices {
		t.Errorf("Tooltip = %q, want %q", out.Tooltip, testTooltipNoDevices)
	}
}

func TestBuildWaybarOutputOnWithDevices(t *testing.T) {
	devices := []BluetoothDevice{
		{MAC: testMACMouse, Name: testNameMouse, Paired: true},
		{MAC: testMACHeadphones, Name: testNameHeadphones, Connected: true, Paired: true},
		{MAC: testMACOther}, // no name: falls back to the MAC
	}
	out := buildWaybarOutput(true, devices, nil, nil)
	if out.Class != classOn {
		t.Errorf("Class = %q, want %q", out.Class, classOn)
	}
	if out.Text != waybarGlyph+" 1" {
		t.Errorf("Text = %q, want %q", out.Text, waybarGlyph+" 1")
	}

	tooltip := out.Tooltip
	for _, want := range []string{
		"Connected:",
		"\n  ● " + testNameHeadphones + " (" + testMACHeadphones + ")",
		"Paired:",
		"\n  ◐ " + testNameMouse + " (" + testMACMouse + ")",
		"Other:",
		"\n  ○ " + testMACOther + " (" + testMACOther + ")",
	} {
		if !strings.Contains(tooltip, want) {
			t.Errorf("Tooltip = %q, want it to contain %q", tooltip, want)
		}
	}
	// Connected devices must be listed before paired and other ones.
	if strings.Index(tooltip, "Connected:") > strings.Index(tooltip, "Paired:") {
		t.Errorf("Tooltip = %q, want Connected before Paired", tooltip)
	}
	if !strings.HasSuffix(tooltip, waybarTooltipFooter) {
		t.Errorf("Tooltip = %q, want it to end with %q", tooltip, waybarTooltipFooter)
	}
}

func TestBuildWaybarOutputOnSortsByName(t *testing.T) {
	devices := []BluetoothDevice{
		{MAC: testMACMouse, Name: "Zeta Mouse", Connected: true},
		{MAC: testMACHeadphones, Name: "Alpha Headphones", Connected: true},
	}
	out := buildWaybarOutput(true, devices, nil, nil)
	if strings.Index(out.Tooltip, "Alpha Headphones") > strings.Index(out.Tooltip, "Zeta Mouse") {
		t.Errorf("Tooltip = %q, want devices sorted by name", out.Tooltip)
	}
	if out.Text != waybarGlyph+" 2" {
		t.Errorf("Text = %q, want %q", out.Text, waybarGlyph+" 2")
	}
}

func TestBuildWaybarOutputOnWithDeviceListError(t *testing.T) {
	out := buildWaybarOutput(true, nil, nil, errors.New("list failed"))
	if out.Class != classOn {
		t.Errorf("Class = %q, want %q", out.Class, classOn)
	}
	if out.Text != waybarGlyph {
		t.Errorf("Text = %q, want %q", out.Text, waybarGlyph)
	}
	if !strings.Contains(out.Tooltip, "list failed") {
		t.Errorf("Tooltip = %q, want it to contain the error", out.Tooltip)
	}
	if !strings.HasSuffix(out.Tooltip, waybarTooltipFooter) {
		t.Errorf("Tooltip = %q, want it to end with %q", out.Tooltip, waybarTooltipFooter)
	}
}

// TestQueryWaybarStatusOn drives the full pipeline with the bluetoothctl
// seam mocked.
func TestQueryWaybarStatusOn(t *testing.T) {
	original := runBluetoothctl
	t.Cleanup(func() { runBluetoothctl = original })
	runBluetoothctl = func(_ context.Context, args ...string) ([]byte, error) {
		switch {
		case len(args) == 1 && args[0] == "show":
			return []byte("Controller AA:BB:CC:DD:EE:FF\n\tPowered: yes\n"), nil
		case len(args) == 1 && args[0] == "devices":
			return []byte("Device " + testMACHeadphones + " " + testNameHeadphones + "\n"), nil
		case len(args) == 2 && args[0] == "info" && args[1] == testMACHeadphones:
			return []byte("\tName: " + testNameHeadphones + "\n\tConnected: yes\n\tPaired: yes\n\tTrusted: yes\n"), nil
		}
		return nil, errors.New("unexpected call: " + strings.Join(args, " "))
	}

	out := queryWaybarStatus(context.Background())
	if out.Class != classOn {
		t.Errorf("Class = %q, want %q", out.Class, classOn)
	}
	if out.Text != waybarGlyph+" 1" {
		t.Errorf("Text = %q, want %q", out.Text, waybarGlyph+" 1")
	}
	if !strings.Contains(out.Tooltip, testNameHeadphones) {
		t.Errorf("Tooltip = %q, want it to contain %q", out.Tooltip, testNameHeadphones)
	}
}

// TestQueryWaybarStatusOff must not touch the device list at all.
func TestQueryWaybarStatusOff(t *testing.T) {
	original := runBluetoothctl
	t.Cleanup(func() { runBluetoothctl = original })
	runBluetoothctl = func(_ context.Context, args ...string) ([]byte, error) {
		if len(args) != 1 || args[0] != "show" {
			return nil, errors.New("unexpected call: " + strings.Join(args, " "))
		}
		return []byte("Controller AA:BB:CC:DD:EE:FF\n\tPowered: no\n"), nil
	}

	out := queryWaybarStatus(context.Background())
	if out.Class != classOff {
		t.Errorf("Class = %q, want %q", out.Class, classOff)
	}
	if out.Tooltip != testTooltipOff {
		t.Errorf("Tooltip = %q, want %q", out.Tooltip, testTooltipOff)
	}
}

func TestQueryWaybarStatusAdapterError(t *testing.T) {
	original := runBluetoothctl
	t.Cleanup(func() { runBluetoothctl = original })
	runBluetoothctl = func(_ context.Context, _ ...string) ([]byte, error) {
		return nil, errors.New("bluetoothctl not found in PATH")
	}

	out := queryWaybarStatus(context.Background())
	if out.Class != classError {
		t.Errorf("Class = %q, want %q", out.Class, classError)
	}
	if !strings.Contains(out.Tooltip, "bluetoothctl") {
		t.Errorf("Tooltip = %q, want it to mention bluetoothctl", out.Tooltip)
	}
}

// TestWaybarOutputJSONShape pins the JSON contract the bars consume.
func TestWaybarOutputJSONShape(t *testing.T) {
	out := buildWaybarOutput(true, nil, nil, nil)
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"text", "tooltip", "class"} {
		if _, ok := m[key]; !ok {
			t.Errorf("JSON %s is missing key %q", b, key)
		}
	}
	if len(m) != 3 {
		t.Errorf("JSON %s has %d keys, want exactly text/tooltip/class", b, len(m))
	}
}
