package main

import "strconv"

// planLabel is the fullest window of a plan as "30%", or "–" when the usage is unknown.
func planLabel(ls []Limit) string {
	if len(ls) == 0 {
		return "–"
	}
	top := ls[0].Pct
	for _, l := range ls {
		top = max(top, l.Pct)
	}
	return fmtPct(top)
}

func fmtPct(p float64) string { return strconv.Itoa(int(p+0.5)) + "%" }
