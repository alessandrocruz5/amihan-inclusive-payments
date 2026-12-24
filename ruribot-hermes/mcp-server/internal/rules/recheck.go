package rules

import "sort"

// Recheck is what a return visit changed against an earlier assessment. Item ids and flag ids only.
// No list is ever nil.
type Recheck struct {
	Resolved     []string `json:"resolved"`
	StillOpen    []string `json:"still_open"`
	NewGaps      []string `json:"new_gaps"`
	FlagsCleared []string `json:"flags_cleared"`
	FlagsNew     []string `json:"flags_new"`
}

// Compare ports caselog.compare: item lists follow the order of items; flag lists are sorted.
func Compare(prevItems []Item, prevFlags []Flag, items []Item, flags []Flag) Recheck {
	before := map[string]string{}
	for _, i := range prevItems {
		before[i.ID] = i.Status
	}
	// now: Python dict semantics (first position, last value wins).
	var order []string
	now := map[string]string{}
	for _, i := range items {
		if _, seen := now[i.ID]; !seen {
			order = append(order, i.ID)
		}
		now[i.ID] = i.Status
	}
	r := Recheck{Resolved: []string{}, StillOpen: []string{}, NewGaps: []string{}}
	for _, k := range order {
		v := now[k]
		prev, had := before[k]
		wasOpen := had && prev != "present"
		switch {
		case wasOpen && v == "present":
			r.Resolved = append(r.Resolved, k)
		case wasOpen:
			r.StillOpen = append(r.StillOpen, k)
		}
		if had && prev == "present" && v != "present" {
			r.NewGaps = append(r.NewGaps, k)
		}
	}
	fb, fn := flagIDs(prevFlags), flagIDs(flags)
	r.FlagsCleared, r.FlagsNew = minus(fb, fn), minus(fn, fb)
	return r
}

func flagIDs(fs []Flag) map[string]bool {
	set := map[string]bool{}
	for _, f := range fs {
		set[f.ID] = true
	}
	return set
}

// minus is sorted(a - b).
func minus(a, b map[string]bool) []string {
	out := []string{}
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
