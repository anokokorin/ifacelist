package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestParseOptions(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want options
	}{
		{"defaults", nil, options{}},
		{"up only", []string{"--up-only"}, options{upOnly: true}},
		{"no header", []string{"--no-header"}, options{noHeader: true}},
		{"both", []string{"--up-only", "--no-header"}, options{upOnly: true, noHeader: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseOptions(tt.args)
			if err != nil {
				t.Fatalf("parseOptions returned error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("parseOptions = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseOptionsRejectsExtraArgs(t *testing.T) {
	if _, err := parseOptions([]string{"eth0"}); err == nil {
		t.Fatal("expected error for positional argument")
	}
}

func TestRunFiltersUpInterfaces(t *testing.T) {
	var out bytes.Buffer
	list := func() ([]iface, error) {
		return []iface{
			{Name: "eth0", Up: true, MTU: 1500, Addrs: []string{"192.0.2.10/24"}},
			{Name: "tun0", Up: false, MTU: 1400},
		}, nil
	}
	if err := run([]string{"--up-only", "--no-header"}, &out, list); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	text := out.String()
	if !strings.Contains(text, "eth0") {
		t.Fatalf("missing up interface: %s", text)
	}
	if strings.Contains(text, "tun0") {
		t.Fatalf("down interface was not filtered: %s", text)
	}
}

func TestRunReturnsListError(t *testing.T) {
	listErr := errors.New("network unavailable")
	err := run(nil, &bytes.Buffer{}, func() ([]iface, error) {
		return nil, listErr
	})
	if !errors.Is(err, listErr) {
		t.Fatalf("run error = %v, want %v", err, listErr)
	}
}
