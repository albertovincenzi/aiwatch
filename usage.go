package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Limit is one rate-limit window of a plan: how much is used and when it resets.
type Limit struct {
	Label  string // "5h", "7d"
	Pct    float64
	Resets time.Time
}

// Usage holds the plan limits per app. A nil slice means "unknown".
type Usage struct{ Claude, Codex []Limit }

func (u Usage) For(app string) []Limit {
	switch app {
	case "Claude":
		return u.Claude
	case "Codex":
		return u.Codex
	}
	return nil
}

const (
	claudeEvery   = 5 * time.Minute // the usage endpoint rate-limits hard
	usageEvery    = time.Minute
	codexTailSize = 512 << 10
)

func windowLabel(minutes int) string {
	switch {
	case minutes%1440 == 0:
		return fmt.Sprintf("%dd", minutes/1440)
	case minutes%60 == 0:
		return fmt.Sprintf("%dh", minutes/60)
	}
	return fmt.Sprintf("%dm", minutes)
}

// active drops windows that already reset: their percentage is stale.
func active(ls []Limit, now time.Time) []Limit {
	var out []Limit
	for _, l := range ls {
		if l.Resets.IsZero() || l.Resets.After(now) {
			out = append(out, l)
		}
	}
	return out
}

// parseCodexLimits reads the rate_limits of one Codex session line; nil if the line has none.
func parseCodexLimits(line []byte) []Limit {
	var ev struct {
		Payload struct {
			RateLimits *struct {
				Primary, Secondary *struct {
					UsedPercent   float64 `json:"used_percent"`
					WindowMinutes int     `json:"window_minutes"`
					ResetsAt      int64   `json:"resets_at"`
				}
			} `json:"rate_limits"`
		} `json:"payload"`
	}
	if json.Unmarshal(line, &ev) != nil || ev.Payload.RateLimits == nil {
		return nil
	}
	var out []Limit
	for _, w := range []*struct {
		UsedPercent   float64 `json:"used_percent"`
		WindowMinutes int     `json:"window_minutes"`
		ResetsAt      int64   `json:"resets_at"`
	}{ev.Payload.RateLimits.Primary, ev.Payload.RateLimits.Secondary} {
		if w != nil {
			out = append(out, Limit{windowLabel(w.WindowMinutes), w.UsedPercent, time.Unix(w.ResetsAt, 0)})
		}
	}
	return out
}

// lastCodexLimits finds the newest rate_limits in the tail of a session file.
func lastCodexLimits(path string) []Limit {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil
	}
	size := min(st.Size(), codexTailSize)
	buf := make([]byte, size)
	if _, err := f.ReadAt(buf, st.Size()-size); err != nil {
		return nil
	}
	lines := bytes.Split(buf, []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		if !bytes.Contains(lines[i], []byte(`"rate_limits"`)) {
			continue
		}
		if ls := parseCodexLimits(lines[i]); ls != nil {
			return ls
		}
	}
	return nil
}

// fetchCodex reads the limits from the newest Codex sessions; no network, no token.
func fetchCodex() []Limit {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(home, ".codex", "sessions", "*", "*", "*", "*.jsonl"))
	mod := func(p string) time.Time {
		if st, err := os.Stat(p); err == nil {
			return st.ModTime()
		}
		return time.Time{}
	}
	sort.Slice(files, func(i, j int) bool { return mod(files[i]).After(mod(files[j])) })
	for _, f := range files[:min(len(files), 5)] { // the newest file may have no token_count yet
		if ls := lastCodexLimits(f); ls != nil {
			return active(ls, time.Now())
		}
	}
	return nil
}

type claudeWindow struct {
	Utilization float64 `json:"utilization"`
	ResetsAt    string  `json:"resets_at"`
}

// fetchClaude asks the same endpoint as Claude Code's /usage, with the token of its Keychain item.
func fetchClaude() ([]Limit, error) {
	out, err := exec.Command("security", "find-generic-password", "-s", "Claude Code-credentials", "-w").Output()
	if err != nil {
		return nil, fmt.Errorf("claude credentials: %w", err)
	}
	var cred struct {
		OAuth struct {
			AccessToken string `json:"accessToken"`
		} `json:"claudeAiOauth"`
	}
	if err := json.Unmarshal(out, &cred); err != nil || cred.OAuth.AccessToken == "" {
		return nil, fmt.Errorf("claude credentials: no access token")
	}
	req, _ := http.NewRequest("GET", "https://api.anthropic.com/api/oauth/usage", nil)
	req.Header.Set("Authorization", "Bearer "+cred.OAuth.AccessToken)
	req.Header.Set("anthropic-beta", "oauth-2025-04-20")
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("claude usage: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("claude usage: HTTP %d", resp.StatusCode)
	}
	var body struct {
		FiveHour *claudeWindow `json:"five_hour"`
		SevenDay *claudeWindow `json:"seven_day"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("claude usage: %w", err)
	}
	var ls []Limit
	for _, w := range []struct {
		label string
		w     *claudeWindow
	}{{"5h", body.FiveHour}, {"7d", body.SevenDay}} {
		if w.w == nil {
			continue
		}
		t, _ := time.Parse(time.RFC3339, w.w.ResetsAt)
		ls = append(ls, Limit{w.label, w.w.Utilization, t})
	}
	return ls, nil
}

// usagePoller caches the Claude answer. On error it keeps the last good value and waits for the next period.
type usagePoller struct {
	mu     sync.Mutex
	claude []Limit
	at     time.Time
}

func (p *usagePoller) Get() Usage {
	p.mu.Lock()
	defer p.mu.Unlock()
	if time.Since(p.at) >= claudeEvery {
		p.at = time.Now()
		if ls, err := fetchClaude(); err == nil {
			p.claude = ls
		}
	}
	return Usage{Claude: active(p.claude, time.Now()), Codex: fetchCodex()}
}

// fmtLimit renders "5h 12% ↻ 15:00"; resets more than a day away get the weekday.
func fmtLimit(l Limit) string {
	s := fmt.Sprintf("%s %2.0f%%", l.Label, l.Pct)
	if l.Resets.IsZero() {
		return s
	}
	layout := "15:04"
	if time.Until(l.Resets) > 24*time.Hour {
		layout = "Mon 15:04"
	}
	return s + " ↻ " + l.Resets.Local().Format(layout)
}

// usageTitle is the short form for the menu bar: "✻ 5h 12% 7d 40% · ⌬ 7d 6%".
func usageTitle(u Usage) string {
	var parts []string
	for _, app := range appNames {
		var ws []string
		for _, l := range u.For(app) {
			ws = append(ws, fmt.Sprintf("%s %.0f%%", l.Label, l.Pct))
		}
		if len(ws) > 0 {
			parts = append(parts, appIcons[app]+" "+strings.Join(ws, " "))
		}
	}
	return strings.Join(parts, " · ")
}
