package rules

import (
	"strconv"
	"strings"
)

// Tagalog strings are DRAFTS: a native speaker must check them before any borrower sees them.
var reasons = map[string]map[string]string{
	"en": {
		"illegible":        "illegible",
		"name_unreadable":  "name not readable on document",
		"name_mismatch":    "name on document ({name}) does not match applicant",
		"expired":          "expired on {date}",
		"issue_unreadable": "issue date not readable",
		"too_old":          "issued {date}, older than {days} days",
	},
	"tl": {
		"illegible":        "hindi mabasa",
		"name_unreadable":  "hindi mabasa ang pangalan",
		"name_mismatch":    "hindi tugma ang pangalan sa dokumento ({name})",
		"expired":          "nag-expire noong {date}",
		"issue_unreadable": "hindi mabasa ang petsa ng pag-isyu",
		"too_old":          "inisyu noong {date}, lampas na sa {days} araw",
	},
}

type gapStrings struct{ header, none, missing, problem string }

var gapTexts = map[string]gapStrings{
	"en": {
		header:  "Loan file for {name}: please provide the following in ONE visit:",
		none:    "Loan file for {name}: no gaps found against the checklist.",
		missing: "Missing",
		problem: "Needs replacing",
	},
	"tl": {
		header:  "Para sa loan ni {name}: pakidala po ang mga sumusunod sa ISANG pagbisita:",
		none:    "Kumpleto na po ang mga dokumento ni {name} ayon sa checklist.",
		missing: "Kulang",
		problem: "Kailangang palitan",
	},
}

// RenderReason is the one-line text for a problem. lang is "en" or "tl".
func RenderReason(p Problem, lang string) string {
	text := strings.NewReplacer("{name}", p.Name, "{date}", p.Date, "{days}", strconv.Itoa(p.Days)).
		Replace(reasons[lang][p.Code])
	if lang == "en" && p.Code == "illegible" && p.Note != "" {
		text += " (" + p.Note + ")" // English keeps the reader's note
	}
	return text
}

// GapText is the borrower/teller list of what is missing or needs replacing. unrecognised is unused,
// as in the Python reference.
func GapText(applicant string, items []Item, unrecognised []string, lang string) string {
	t := gapTexts[lang]
	name := strings.NewReplacer("{name}", applicant)
	var gaps []Item
	for _, i := range items {
		if i.Status != "present" {
			gaps = append(gaps, i)
		}
	}
	if len(gaps) == 0 {
		return name.Replace(t.none)
	}
	lines := []string{name.Replace(t.header)}
	for _, i := range gaps {
		verb, label, why := t.missing, i.Label, ""
		if lang == "tl" && i.LabelTL != nil && *i.LabelTL != "" {
			label = *i.LabelTL
		}
		if i.Status != "missing" {
			verb = t.problem
			rs := make([]string, len(i.Problems))
			for k, p := range i.Problems {
				rs[k] = RenderReason(p, lang)
			}
			file := ""
			if i.File != nil {
				file = *i.File
			}
			why = " - " + strings.Join(rs, "; ") + " (" + file + ")"
		}
		lines = append(lines, "- "+verb+": "+label+why+" ["+i.Clause+"]")
	}
	return strings.Join(lines, "\n")
}
