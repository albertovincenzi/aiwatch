package main

import (
	"strings"
	"testing"
)

func TestMenubarTitle(t *testing.T) {
	procs := []Proc{
		{PID: 1, App: "Claude", CPU: 10, MemMB: 100},
		{PID: 2, App: "Claude", CPU: 5, MemMB: 200},
		{PID: 3, App: "Codex", CPU: 1, MemMB: 2048},
	}
	if got, want := menubarTitle(procs), "Cl 15% 300 MB · Co 1% 2.0 GB"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := menubarTitle(nil); got != "aiwatch –" {
		t.Errorf("empty case: %q", got)
	}
}

func TestLaunchAgentPlist(t *testing.T) {
	got := launchAgentPlist("/opt/a&b/aiwatch")
	for _, want := range []string{"<string>/opt/a&amp;b/aiwatch</string><string>--menubar</string>", "<key>RunAtLoad</key><true/>"} {
		if !strings.Contains(got, want) {
			t.Errorf("plist lacks %q:\n%s", want, got)
		}
	}
}
