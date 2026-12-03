package main

import (
	"strings"
	"testing"
)

func TestLaunchAgentPlist(t *testing.T) {
	got := launchAgentPlist("/opt/a&b/aiwatch")
	for _, want := range []string{"<string>/opt/a&amp;b/aiwatch</string><string>--menubar</string>", "<key>RunAtLoad</key><true/>"} {
		if !strings.Contains(got, want) {
			t.Errorf("plist lacks %q:\n%s", want, got)
		}
	}
}
