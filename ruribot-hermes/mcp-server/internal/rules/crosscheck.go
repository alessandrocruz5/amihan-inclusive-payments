package rules

import (
	"strconv"
	"strings"
	"time"

	"ruribot/internal/policy"
)

// Cross-checks between documents. Flags are for the loan officer to look into: they never change a
// checklist status and never block anything. Only legible documents are compared.

var (
	residenceTypes = map[string]bool{"national_id": true, "other_gov_id": true, "barangay_clearance": true,
		"loan_application": true}
	farmTypes = map[string]bool{"land_title": true, "tax_declaration": true, "lease_agreement": true,
		"barangay_farmer_cert": true, "rsbsa_certificate": true, "loan_application": true}
)

const farmTolerance = 1.10

// Flag is one cross-check finding. Record is set only by XC-BANK-ADDR.
type Flag struct {
	ID      string   `json:"id"`
	Clause  string   `json:"clause"`
	Label   string   `json:"label"`
	Message string   `json:"message"`
	Files   []string `json:"files"`
	Record  string   `json:"record,omitempty"`
}

// fmtG is Python's format(v, "g") (S12 #4).
func fmtG(v float64) string { return strconv.FormatFloat(v, 'g', 6, 64) }

// keyed is an ordered list of (file, text) pairs: Python dict insertion order.
type keyed []struct{ name, text string }

func (k keyed) names() []string {
	out := make([]string, len(k))
	for i, e := range k {
		out[i] = e.name
	}
	return out
}

func (k keyed) join(sep string) string {
	parts := make([]string, len(k))
	for i, e := range k {
		parts[i] = e.name + ": " + e.text
	}
	return strings.Join(parts, sep)
}

// residenceKeys gives the barangay key of each legible residence document that shows an address.
func residenceKeys(docs []NamedDoc) keyed {
	var out keyed
	for _, nd := range docs {
		d := nd.Doc
		if !d.Legible || !residenceTypes[d.DocType] || d.Address == nil {
			continue
		}
		if k, ok := BarangayKey(*d.Address); ok {
			out = append(out, struct{ name, text string }{nd.Name, k})
		}
	}
	return out
}

func distinct(k keyed) map[string]bool {
	set := map[string]bool{}
	for _, e := range k {
		set[e.text] = true
	}
	return set
}

func checkAddr(docs []NamedDoc) (string, []string, bool) {
	keys := residenceKeys(docs)
	if len(distinct(keys)) > 1 {
		return "residence barangay differs between documents: " + keys.join("; "), keys.names(), true
	}
	return "", nil, false
}

func checkFarm(docs []NamedDoc) (string, []string, bool) {
	var sizes keyed
	var lo, hi float64
	for _, nd := range docs {
		d := nd.Doc
		if !d.Legible || !farmTypes[d.DocType] || d.FarmSizeHa == nil || !(*d.FarmSizeHa > 0) {
			continue
		}
		v := *d.FarmSizeHa
		if len(sizes) == 0 || v < lo {
			lo = v
		}
		if len(sizes) == 0 || v > hi {
			hi = v
		}
		sizes = append(sizes, struct{ name, text string }{nd.Name, fmtG(v) + " ha"})
	}
	if len(sizes) >= 2 && hi/lo > farmTolerance {
		return "farm size differs by more than 10%: " + sizes.join("; "), sizes.names(), true
	}
	return "", nil, false
}

func checkDates(docs []NamedDoc, today time.Time) (string, []string, bool) {
	var bad keyed
	for _, nd := range docs {
		d := nd.Doc
		if !d.Legible {
			continue
		}
		issued, iok := ParseDate(d.IssueDate)
		expiry, eok := ParseDate(d.ExpiryDate)
		switch {
		case iok && issued.After(today):
			bad = append(bad, struct{ name, text string }{nd.Name,
				"issue date " + issued.Format("2006-01-02") + " is in the future"})
		case iok && eok && expiry.Before(issued):
			bad = append(bad, struct{ name, text string }{nd.Name,
				"expiry " + expiry.Format("2006-01-02") + " is before issue " + issued.Format("2006-01-02")})
		}
	}
	if len(bad) > 0 {
		return bad.join("; "), bad.names(), true
	}
	return "", nil, false
}

// checkAlter reports visible signs of editing, as the reader saw them. A hint for the officer, not detection.
func checkAlter(docs []NamedDoc) (string, []string, bool) {
	var signs keyed
	for _, nd := range docs {
		d := nd.Doc
		if d.Legible && len(d.AlterationSigns) > 0 {
			signs = append(signs, struct{ name, text string }{nd.Name,
				"possible alteration: " + strings.Join(d.AlterationSigns, ", ") + " — inspect the original"})
		}
	}
	if len(signs) > 0 {
		return signs.join("; "), signs.names(), true
	}
	return "", nil, false
}

// checkBankAddr: the bank's customer record is in a different barangay from the residence documents.
func checkBankAddr(docs []NamedDoc, lk *Lookup) (string, []string, string, bool) {
	if lk == nil || lk.Status != "found" {
		return "", nil, "", false
	}
	keys := residenceKeys(docs)
	bankKey, ok := BarangayKey(lk.Address)
	if len(keys) > 0 && ok && !distinct(keys)[bankKey] {
		msg := "address differs from bank record " + lk.CustomerID + " (barangay " + bankKey + "); documents: " +
			keys.join("; ")
		return msg, keys.names(), "customers.csv#" + lk.CustomerID, true
	}
	return "", nil, "", false
}

// CrossCheck runs, in the Python order, the product's cross-checks. Checks the product doesn't list are
// skipped. Never returns nil.
func CrossCheck(p policy.Product, docs []NamedDoc, today time.Time, lk *Lookup) []Flag {
	flags := []Flag{}
	add := func(id, msg string, files []string, record string) {
		r, ok := p.Rule(id)
		if !ok {
			return
		}
		flags = append(flags, Flag{ID: id, Clause: r.Clause, Label: r.Label, Message: msg, Files: files, Record: record})
	}
	if msg, files, ok := checkAddr(docs); ok {
		add("XC-ADDR", msg, files, "")
	}
	if msg, files, ok := checkFarm(docs); ok {
		add("XC-FARM", msg, files, "")
	}
	if msg, files, ok := checkDates(docs, today); ok {
		add("XC-DATE", msg, files, "")
	}
	if msg, files, ok := checkAlter(docs); ok {
		add("XC-ALTER", msg, files, "")
	}
	if msg, files, record, ok := checkBankAddr(docs, lk); ok {
		add("XC-BANK-ADDR", msg, files, record)
	}
	return flags
}
