package main

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestFilterUp(t *testing.T) {
	records := []iface{
		{Name: "eth0", Up: true, MTU: 1500},
		{Name: "lo", Up: true, MTU: 65536},
		{Name: "tun0", Up: false, MTU: 1400},
	}
	tests := []struct {
		name   string
		upOnly bool
		want   []string
	}{
		{"all records", false, []string{"eth0", "lo", "tun0"}},
		{"up only", true, []string{"eth0", "lo"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filterUp(records, tt.upOnly)
			names := make([]string, 0, len(got))
			for _, record := range got {
				names = append(names, record.Name)
			}
			if !reflect.DeepEqual(names, tt.want) {
				t.Fatalf("filterUp names = %v, want %v", names, tt.want)
			}
		})
	}
}

func TestWriteTable(t *testing.T) {
	records := []iface{
		{Name: "eth0", Up: true, MTU: 1500, Addrs: []string{"192.0.2.10/24", "2001:db8::10/64"}},
		{Name: "lo", Up: true, MTU: 65536, Addrs: []string{"127.0.0.1/8"}},
		{Name: "tun0", Up: false, MTU: 1400},
	}
	var buf bytes.Buffer
	if err := writeTable(&buf, records, true); err != nil {
		t.Fatalf("writeTable returned error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("got %d lines, want 4\n%s", len(lines), buf.String())
	}
	header := strings.Fields(lines[0])
	wantHeader := []string{"NAME", "STATE", "MTU", "ADDRESSES"}
	if !reflect.DeepEqual(header, wantHeader) {
		t.Fatalf("header = %v, want %v", header, wantHeader)
	}
	if !strings.Contains(lines[1], "eth0") || !strings.Contains(lines[1], "192.0.2.10/24") {
		t.Fatalf("eth0 row missing expected values: %s", lines[1])
	}
	if !strings.Contains(lines[3], "tun0") || !strings.Contains(lines[3], "down") || !strings.Contains(lines[3], " -") {
		t.Fatalf("tun0 row missing expected values: %s", lines[3])
	}
}

func TestWriteTableNoHeader(t *testing.T) {
	var buf bytes.Buffer
	records := []iface{{Name: "lo", Up: true, MTU: 65536, Addrs: []string{"127.0.0.1/8"}}}
	if err := writeTable(&buf, records, false); err != nil {
		t.Fatalf("writeTable returned error: %v", err)
	}
	if strings.Contains(buf.String(), "NAME") {
		t.Fatalf("unexpected header: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "127.0.0.1/8") {
		t.Fatalf("missing address: %s", buf.String())
	}
}

func TestStateName(t *testing.T) {
	tests := []struct {
		name string
		up   bool
		want string
	}{
		{"up", true, "up"},
		{"down", false, "down"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stateName(tt.up); got != tt.want {
				t.Fatalf("stateName(%v) = %q, want %q", tt.up, got, tt.want)
			}
		})
	}
}
