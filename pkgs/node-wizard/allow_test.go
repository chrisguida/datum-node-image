package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseAllowList(t *testing.T) {
	got, bad := parseAllowList("203.0.113.7\n 198.51.100.0/24, 2001:db8::1  # home\n\n203.0.113.7\n10.1.2.3/8\n")
	if bad != "" {
		t.Fatalf("unexpected bad entry %q", bad)
	}
	want := []string{"203.0.113.7", "198.51.100.0/24", "2001:db8::1", "10.0.0.0/8"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, bad := parseAllowList("  \n# nothing\n"); bad != "" || len(got) != 0 {
		t.Errorf("empty list: %v %q", got, bad)
	}
	for _, in := range []string{"example.com", "1.2.3", "1.2.3.4/33", "fe80::1%eth0", "1.2.3.4;reboot", "-j ACCEPT"} {
		if _, bad := parseAllowList(in); bad == "" {
			t.Errorf("%q was accepted", in)
		}
	}
}

func TestWriteAllowList(t *testing.T) {
	a := &App{cfg: config{StratumAllowFile: filepath.Join(t.TempDir(), "stratum-allow")}}
	if err := a.writeAllowList([]string{"203.0.113.7", "10.0.0.0/8"}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(a.cfg.StratumAllowFile); string(b) != "203.0.113.7\n10.0.0.0/8\n" {
		t.Errorf("file: %q", b)
	}
	if got := a.readAllowList(); got != "203.0.113.7\n10.0.0.0/8" {
		t.Errorf("read back: %q", got)
	}
	if err := a.writeAllowList(nil); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(a.cfg.StratumAllowFile); len(b) != 0 {
		t.Errorf("empty list left %q", b)
	}
}
