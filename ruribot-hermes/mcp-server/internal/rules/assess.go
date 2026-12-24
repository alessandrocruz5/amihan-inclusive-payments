package rules

import (
	"time"

	"ruribot/internal/policy"
)

// Counts is the number of checklist items by status.
type Counts struct {
	Present int `json:"present"`
	Problem int `json:"problem"`
	Missing int `json:"missing"`
}

// Assessment is everything the rules derive from a case's documents. It decides nothing:
// Complete only says that no checklist item is missing or has a problem.
type Assessment struct {
	Product      string            `json:"product"`
	Items        []Item            `json:"items"`
	Unrecognised []string          `json:"unrecognised"`
	Extra        []string          `json:"extra"`
	Flags        []Flag            `json:"flags"`
	Counts       Counts            `json:"counts"`
	Complete     bool              `json:"complete"`
	GapText      map[string]string `json:"gap_text"`
}

// Assess runs Evaluate, then CrossCheck with the lookup, then counts and the gap text in en and tl.
func Assess(p policy.Product, applicant string, docs []NamedDoc, lk Lookup, today time.Time) Assessment {
	items, unrec, extra := Evaluate(p, applicant, docs, today)
	flags := CrossCheck(p, docs, today, &lk)
	var c Counts
	for _, i := range items {
		switch i.Status {
		case "present":
			c.Present++
		case "problem":
			c.Problem++
		case "missing":
			c.Missing++
		}
	}
	return Assessment{
		Product: p.Name, Items: items, Unrecognised: unrec, Extra: extra, Flags: flags, Counts: c,
		Complete: c.Problem == 0 && c.Missing == 0,
		GapText: map[string]string{
			"en": GapText(applicant, items, unrec, "en"),
			"tl": GapText(applicant, items, unrec, "tl"),
		},
	}
}
