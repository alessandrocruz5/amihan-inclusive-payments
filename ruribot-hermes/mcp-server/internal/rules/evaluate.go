package rules

import (
	"encoding/json"
	"strings"
	"time"

	"ruribot/internal/policy"
)

// Problem is one reason a document doesn't satisfy a checklist item.
// Codes: illegible (Note), name_unreadable, name_mismatch (Name), expired (Date),
// issue_unreadable, too_old (Date, Days).
type Problem struct {
	Code string
	Note string
	Name string
	Date string
	Days int
}

// MarshalJSON writes exactly the Python keys for each code.
func (p Problem) MarshalJSON() ([]byte, error) {
	switch p.Code {
	case "illegible":
		return json.Marshal(struct {
			Code string `json:"code"`
			Note string `json:"note"`
		}{p.Code, p.Note})
	case "name_mismatch":
		return json.Marshal(struct {
			Code string `json:"code"`
			Name string `json:"name"`
		}{p.Code, p.Name})
	case "expired":
		return json.Marshal(struct {
			Code string `json:"code"`
			Date string `json:"date"`
		}{p.Code, p.Date})
	case "too_old":
		return json.Marshal(struct {
			Code string `json:"code"`
			Date string `json:"date"`
			Days int    `json:"days"`
		}{p.Code, p.Date, p.Days})
	}
	return json.Marshal(struct {
		Code string `json:"code"`
	}{p.Code})
}

// Item is one checklist row after evaluation. Status: present, problem or missing.
type Item struct {
	ID       string    `json:"id"`
	Label    string    `json:"label"`
	LabelTL  *string   `json:"label_tl"`
	Clause   string    `json:"clause"`
	File     *string   `json:"file"`
	Reason   string    `json:"reason"`
	Problems []Problem `json:"problems"`
	Status   string    `json:"status"`
}

// ProblemsFor lists why d doesn't satisfy it (S12 #9).
func ProblemsFor(it policy.Item, d Doc, applicant string, today time.Time) []Problem {
	if !d.Legible {
		return []Problem{{Code: "illegible", Note: d.LegibilityNote}}
	}
	out := []Problem{}
	if it.NameMatch {
		if d.NameOnDocument == nil || *d.NameOnDocument == "" {
			out = append(out, Problem{Code: "name_unreadable"})
		} else if !NamesMatch(applicant, *d.NameOnDocument) {
			out = append(out, Problem{Code: "name_mismatch", Name: *d.NameOnDocument})
		}
	}
	if it.Expiry {
		if exp, ok := ParseDate(d.ExpiryDate); ok && exp.Before(today) {
			out = append(out, Problem{Code: "expired", Date: exp.Format("2006-01-02")})
		}
	}
	if it.MaxAgeDays != 0 {
		issued, ok := ParseDate(d.IssueDate)
		if !ok {
			out = append(out, Problem{Code: "issue_unreadable"})
		} else if issued.Before(today.AddDate(0, 0, -it.MaxAgeDays)) {
			out = append(out, Problem{Code: "too_old", Date: issued.Format("2006-01-02"), Days: it.MaxAgeDays})
		}
	}
	return out
}

// Evaluate checks docs against the product checklist (S12 #10). unrecognised are files whose type no
// item accepts; extra are accepted files that no item chose. Neither is ever nil.
func Evaluate(p policy.Product, applicant string, docs []NamedDoc, today time.Time) (items []Item, unrecognised, extra []string) {
	items = []Item{}
	used := map[string]bool{}
	accepted := map[string]bool{}
	for _, it := range p.Items {
		for _, t := range it.Accepts {
			accepted[t] = true
		}
		row := Item{ID: it.ID, Label: it.Label, Clause: it.Clause, Problems: []Problem{}}
		if it.LabelTL != "" {
			tl := it.LabelTL
			row.LabelTL = &tl
		}
		var cands []NamedDoc
		for _, nd := range docs {
			for _, t := range it.Accepts {
				if nd.Doc.DocType == t {
					cands = append(cands, nd)
					break
				}
			}
		}
		if len(cands) == 0 {
			row.Status, row.Reason = "missing", "no matching document uploaded"
			items = append(items, row)
			continue
		}
		var first *NamedDoc
		var firstProblems []Problem
		for i := range cands {
			probs := ProblemsFor(it, cands[i].Doc, applicant, today)
			if len(probs) == 0 {
				name := cands[i].Name
				row.Status, row.File = "present", &name
				first = nil
				break
			}
			if first == nil {
				first, firstProblems = &cands[i], probs
			}
		}
		if row.Status == "" {
			name := first.Name
			row.Status, row.File, row.Problems = "problem", &name, firstProblems
			reasons := make([]string, len(firstProblems))
			for i, pr := range firstProblems {
				reasons[i] = RenderReason(pr, "en")
			}
			row.Reason = strings.Join(reasons, "; ")
		}
		used[*row.File] = true
		items = append(items, row)
	}
	unrecognised, extra = []string{}, []string{}
	for _, nd := range docs {
		switch {
		case !accepted[nd.Doc.DocType]:
			unrecognised = append(unrecognised, nd.Name)
		case !used[nd.Name]:
			extra = append(extra, nd.Name)
		}
	}
	return items, unrecognised, extra
}

// ManilaToday returns the civil date in Asia/Manila at 00:00 UTC.
func ManilaToday(now time.Time) time.Time {
	loc, err := time.LoadLocation("Asia/Manila")
	if err != nil {
		loc = time.FixedZone("Asia/Manila", 8*3600) // no DST there
	}
	y, m, d := now.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
