package rules

import (
	"strconv"
	"strings"

	"ruribot/internal/policy"
)

// The loan file. Every line starting with "- " cites a document [src: …], a rule [rule: …] or a record
// [record: …]. Amounts are shown as read: no ratios, no scores, no computed affordability. The file makes
// no decision; the footer says the officer decides.

// Footer is the fixed last line of every loan file.
const Footer = "RuriBot prepares this file. It makes no decision and no recommendation; the loan officer decides."

// OneLine flattens untrusted document text so it can't add lines to the file (S12 #6).
func OneLine(s string) string { return strings.Join(pyFields(s), " ") }

// PHP formats an amount as "PHP 1,234.50" (S12 #5).
func PHP(x float64) string {
	s := strconv.FormatFloat(x, 'f', 2, 64)
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	intPart, frac, _ := strings.Cut(s, ".")
	var b strings.Builder
	for i, r := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return "PHP " + sign + b.String() + "." + frac
}

func cite(kind string, refs []string) string {
	parts := make([]string, len(refs))
	for i, r := range refs {
		parts[i] = "[" + kind + ": " + r + "]"
	}
	return strings.Join(parts, " ")
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func sectionApplicant(applicant string, docs []NamedDoc) []string {
	lines := []string{"- Name as entered by officer: " + OneLine(applicant) + " [src: officer entry]"}
	for _, nd := range docs {
		if n := deref(nd.Doc.NameOnDocument); n != "" {
			lines = append(lines, "- Name on "+nd.Name+": "+OneLine(n)+" [src: "+nd.Name+"]")
		}
	}
	return lines
}

func sectionChecklist(items []Item) []string {
	lines := []string{}
	for _, i := range items {
		rule, file := "[rule: "+i.Clause+"]", deref(i.File)
		switch i.Status {
		case "present":
			lines = append(lines, "- "+i.Label+": Present ("+file+") "+rule+" [src: "+file+"]")
		case "problem":
			lines = append(lines, "- "+i.Label+": Problem — "+OneLine(i.Reason)+" ("+file+") "+rule+" [src: "+file+"]")
		default:
			lines = append(lines, "- "+i.Label+": Missing "+rule)
		}
	}
	return lines
}

func sectionFlags(flags []Flag, checksRun []string) []string {
	if len(flags) == 0 {
		return []string{"- None raised " + cite("rule", checksRun)}
	}
	lines := make([]string, len(flags))
	for k, f := range flags {
		line := "- " + f.Label + ": " + OneLine(f.Message) + " [rule: " + f.Clause + "] " + cite("src", f.Files)
		if f.Record != "" {
			line += " [record: " + f.Record + "]"
		}
		lines[k] = line
	}
	return lines
}

func sectionBank(lk *Lookup) []string {
	switch lk.Status {
	case "not_found":
		return []string{"- No existing customer record found by exact name [record: customers.csv]"}
	case "ambiguous":
		return []string{"- More than one possible record (" + strings.Join(lk.Candidates, ", ") +
			"); officer to confirm [record: customers.csv#" + strings.Join(lk.Candidates, ",") + "]"}
	}
	cid, sm := lk.CustomerID, lk.Summary
	lines := []string{"- Existing customer " + cid + " since " + lk.MemberSince + " [record: customers.csv#" + cid + "]"}
	if len(lk.Loans) == 0 {
		return append(lines, "- Past loans: 0 [record: loans.csv]")
	}
	counts := strconv.Itoa(sm["paid_on_time"]) + " paid on time, " + strconv.Itoa(sm["paid_late"]) + " paid late, " +
		strconv.Itoa(sm["open"]) + " open"
	if sm["written_off"] != 0 {
		counts += ", " + strconv.Itoa(sm["written_off"]) + " written off"
	}
	ids := make([]string, len(lk.Loans))
	for i, ln := range lk.Loans {
		ids[i] = ln.LoanID
	}
	return append(lines, "- Past loans: "+strconv.Itoa(len(lk.Loans))+" ("+counts+") [record: loans.csv#"+
		strings.Join(ids, ",")+"]")
}

func sectionEvidence(docs []NamedDoc, incomeTypes []string) []string {
	var farm, income, requested, addresses []string
	for _, nd := range docs {
		n, d := nd.Name, nd.Doc
		if !d.Legible {
			continue
		}
		if d.FarmSizeHa != nil {
			farm = append(farm, "- Farm size: "+fmtG(*d.FarmSizeHa)+" ha [src: "+n+"]")
		}
		if d.AmountPHP != nil {
			switch {
			case contains(incomeTypes, d.DocType):
				income = append(income, "- Income evidence amount: "+PHP(*d.AmountPHP)+" [src: "+n+"]")
			case d.DocType == "loan_application":
				requested = append(requested, "- Requested loan amount: "+PHP(*d.AmountPHP)+" [src: "+n+"]")
			}
		}
		if a := deref(d.Address); a != "" {
			addresses = append(addresses, "- Address on "+n+": "+OneLine(a)+" [src: "+n+"]")
		}
	}
	lines := append(append(append(farm, income...), requested...), addresses...)
	if len(lines) == 0 {
		return []string{"- No farm size, amount or address could be read [src: reader output]"}
	}
	return lines
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func sectionOpenItems(items []Item, unrec, extra []string) []string {
	lines := []string{}
	for _, i := range items {
		rule := "[rule: " + i.Clause + "]"
		switch i.Status {
		case "missing":
			lines = append(lines, "- Missing: "+i.Label+" "+rule)
		case "problem":
			file := deref(i.File)
			lines = append(lines, "- Needs replacing: "+i.Label+" — "+OneLine(i.Reason)+" ("+file+") "+rule+
				" [src: "+file+"]")
		}
	}
	if len(unrec) > 0 {
		lines = append(lines, "- Files not matched to any requirement: "+strings.Join(unrec, ", ")+" "+cite("src", unrec))
	}
	if len(extra) > 0 {
		lines = append(lines, "- Extra copies not used: "+strings.Join(extra, ", ")+" "+cite("src", extra))
	}
	if len(lines) == 0 {
		clauses := make([]string, len(items))
		for k, i := range items {
			clauses[k] = i.Clause
		}
		lines = append(lines, "- Nothing open against the checklist "+cite("rule", clauses))
	}
	return lines
}

// BuildLoanFile renders the cited loan file as markdown (S12 #13). prepared is YYYY-MM-DD (Asia/Manila).
// Section 5 (Bank records) is present iff lk is non-nil.
func BuildLoanFile(p policy.Product, applicant string, items []Item, flags []Flag, docs []NamedDoc, unrec, extra []string,
	lk *Lookup, caseID, prepared string) string {
	checksRun := make([]string, len(p.CrossChecks))
	for i, c := range p.CrossChecks {
		checksRun[i] = c.Clause
	}
	type section struct {
		title string
		lines []string
	}
	sections := []section{
		{"1. Applicant", sectionApplicant(applicant, docs)},
		{"2. Checklist", sectionChecklist(items)},
		{"3. Cross-check flags", sectionFlags(flags, checksRun)},
		{"4. Evidence read from documents", sectionEvidence(docs, p.IncomeTypes)},
	}
	if lk != nil {
		sections = append(sections, section{"5. Bank records", sectionBank(lk)})
	}
	sections = append(sections, section{"6. Open items for the borrower (one visit)", sectionOpenItems(items, unrec, extra)})

	out := []string{"# Loan file: " + OneLine(applicant) + " (prepared " + prepared + ", case " + caseID + ")"}
	for _, s := range sections {
		out = append(out, "", "## "+s.title)
		out = append(out, s.lines...)
	}
	out = append(out, "", "---", Footer)
	return strings.Join(out, "\n") + "\n"
}
