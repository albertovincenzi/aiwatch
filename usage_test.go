package main

import (
	"bytes"
	"image/png"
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

func TestPlanLabel(t *testing.T) {
	if got := planLabel([]Limit{{Label: "5h", Pct: 12}, {Label: "7d", Pct: 40.4}}); got != "40%" {
		t.Errorf("got %q", got)
	}
	if got := planLabel(nil); got != "–" {
		t.Errorf("unknown: %q", got)
	}
}

func TestRenderBar(t *testing.T) {
	data, err := renderBar(Usage{Claude: []Limit{{Label: "5h", Pct: 30}}})
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dy() != barHeight || b.Dx() < 2*logoSize {
		t.Errorf("unexpected size %v", b)
	}
}
