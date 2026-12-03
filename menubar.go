package main

import (
	"encoding/xml"
	"strings"
)

// totals sums CPU and memory of the processes of one app.
func totals(procs []Proc, app string) (cpu, mem float64, n int) {
	for _, p := range procs {
		if p.App == app {
			cpu, mem, n = cpu+p.CPU, mem+p.MemMB, n+1
		}
	}
	return
}

const launchAgentLabel = "com.aiwatch.menubar"

// launchAgentPlist is the LaunchAgent that starts the menu bar at login.
// It has no KeepAlive, so "Quit aiwatch" stays quit until the next login.
func launchAgentPlist(exe string) string {
	var esc strings.Builder
	_ = xml.EscapeText(&esc, []byte(exe))
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>` + launchAgentLabel + `</string>
<key>ProgramArguments</key><array><string>` + esc.String() + `</string><string>--menubar</string></array>
<key>RunAtLoad</key><true/>
</dict></plist>
`
}
