//go:build darwin

package main

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"fyne.io/systray"
)

const menubarSlots = 6 // kill entries per app; the systray menu cannot grow, so the slots are fixed

type appMenu struct {
	app  string
	head *systray.MenuItem
	kids [menubarSlots]*systray.MenuItem
	mu   sync.Mutex
	pids [menubarSlots][]int
}

// runMenubar shows the totals in the macOS menu bar. Each app is a submenu of kill entries.
func runMenubar() error {
	systray.Run(onMenubarReady, nil)
	return nil
}

func onMenubarReady() {
	menus := make([]*appMenu, len(appNames))
	for i, app := range appNames {
		m := &appMenu{app: app, head: systray.AddMenuItem(app, "")}
		for j := range m.kids {
			m.kids[j] = m.head.AddSubMenuItem("", "Send SIGTERM")
			m.kids[j].Hide()
			go m.watchClicks(j)
		}
		menus[i] = m
	}
	systray.AddSeparator()
	limitItems := map[string]*systray.MenuItem{}
	for _, app := range []string{"Claude", "Codex"} {
		it := systray.AddMenuItem(app+" limits — …", "")
		it.Disable()
		limitItems[app] = it
	}
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit aiwatch", "")
	go func() { <-quit.ClickedCh; systray.Quit() }()

	var usage atomic.Value // Usage
	usage.Store(Usage{})
	go func() {
		var poller usagePoller
		for ; ; time.Sleep(usageEvery) {
			u := poller.Get()
			usage.Store(u)
			for app, it := range limitItems {
				it.SetTitle(limitsMenuText(app, u.For(app)))
			}
		}
	}()

	go func() {
		for ; ; time.Sleep(refreshEvery) {
			procs, err := Sample()
			if err != nil {
				systray.SetTitle("aiwatch !")
				continue
			}
			title := menubarTitle(procs)
			if lim := usageTitle(usage.Load().(Usage)); lim != "" {
				title += " │ " + lim
			}
			systray.SetTitle(title)
			for _, m := range menus {
				m.refresh(procs)
			}
		}
	}()
}

func limitsMenuText(app string, ls []Limit) string {
	if len(ls) == 0 {
		return app + " limits — unknown"
	}
	parts := make([]string, len(ls))
	for i, l := range ls {
		parts[i] = fmtLimit(l)
	}
	return app + " limits — " + strings.Join(parts, " · ")
}

func (m *appMenu) watchClicks(slot int) {
	for range m.kids[slot].ClickedCh {
		m.mu.Lock()
		pids := m.pids[slot]
		m.mu.Unlock()
		killCmd(pids, syscall.SIGTERM)()
	}
}

func (m *appMenu) refresh(procs []Proc) {
	cpu, mem, n := totals(procs, m.app)
	if n == 0 {
		m.head.SetTitle(m.app + " — not running")
	} else {
		m.head.SetTitle(fmt.Sprintf("%s — CPU %.0f%% · %s", m.app, cpu, fmtMem(mem)))
	}
	rows := buildRows(procs, m.app, "cpu", nil)
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, kid := range m.kids {
		if i >= len(rows) {
			m.pids[i] = nil
			kid.Hide()
			continue
		}
		r := rows[i]
		m.pids[i] = r.PIDs
		kid.SetTitle(fmt.Sprintf("Kill %s · %.0f%% · %s", clip(r.label(), 40), r.CPU, fmtMem(r.MemMB)))
		kid.Show()
	}
}
