package main

import (
	"testing"
	"time"
)

func TestWindowLabel(t *testing.T) {
	for min, want := range map[int]string{300: "5h", 10080: "7d", 45: "45m"} {
		if got := windowLabel(min); got != want {
			t.Errorf("windowLabel(%d) = %q, want %q", min, got, want)
		}
	}
}

func TestParseCodexLimits(t *testing.T) {
	line := []byte(`{"payload":{"type":"token_count","rate_limits":{"primary":{"used_percent":6.0,"window_minutes":10080,"resets_at":1796890669},"secondary":null}}}`)
	ls := parseCodexLimits(line)
	if len(ls) != 1 || ls[0].Label != "7d" || ls[0].Pct != 6 || ls[0].Resets.Unix() != 1796890669 {
		t.Errorf("got %+v", ls)
	}
	if got := parseCodexLimits([]byte(`{"payload":{"rate_limits":null}}`)); got != nil {
		t.Errorf("null rate_limits: got %+v", got)
	}
	if got := parseCodexLimits([]byte(`not json`)); got != nil {
		t.Errorf("bad json: got %+v", got)
	}
}

func TestActiveDropsExpired(t *testing.T) {
	now := time.Now()
	got := active([]Limit{{"5h", 90, now.Add(-time.Minute)}, {"7d", 10, now.Add(time.Hour)}}, now)
	if len(got) != 1 || got[0].Label != "7d" {
		t.Errorf("got %+v", got)
	}
}

func TestUsageTitle(t *testing.T) {
	u := Usage{
		Claude: []Limit{{Label: "5h", Pct: 12}, {Label: "7d", Pct: 40}},
		Codex:  []Limit{{Label: "7d", Pct: 6}},
	}
	if got, want := usageTitle(u), "Cl 5h 12% 7d 40% · Co 7d 6%"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := usageTitle(Usage{}); got != "" {
		t.Errorf("empty: %q", got)
	}
}
