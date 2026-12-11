package main

import (
	"reflect"
	"testing"
)

func TestFilterUpKeepsInputOrder(t *testing.T) {
	records := []iface{
		{Name: "lo", Up: true, MTU: 65536},
		{Name: "eth0", Up: true, MTU: 1500},
		{Name: "tun0", Up: false, MTU: 1400},
	}
	before := append([]iface(nil), records...)
	got := filterUp(records, true)
	if !reflect.DeepEqual(records, before) {
		t.Fatalf("filterUp mutated input: got %+v, want %+v", records, before)
	}
	if len(got) != 2 {
		t.Fatalf("filterUp returned %d records, want 2", len(got))
	}
	names := []string{got[0].Name, got[1].Name}
	want := []string{"lo", "eth0"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("filterUp names = %v, want %v", names, want)
	}
}
