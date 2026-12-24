// Package policy loads the embedded product checklists (one YAML file per product).
// The files are build-time assets: a malformed file panics at init.
package policy

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"path"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed *.yaml
var files embed.FS

// Item is one checklist line.
type Item struct {
	ID         string   `yaml:"id"`
	Label      string   `yaml:"label"`
	LabelTL    string   `yaml:"label_tl"`
	Clause     string   `yaml:"clause"`
	Accepts    []string `yaml:"accepts"`
	NameMatch  bool     `yaml:"name_match"`
	Expiry     bool     `yaml:"expiry"`
	MaxAgeDays int      `yaml:"max_age_days"`
}

// CrossCheck describes one cross-document check (its clause and label).
type CrossCheck struct {
	ID     string `yaml:"id"`
	Clause string `yaml:"clause"`
	Label  string `yaml:"label"`
}

// Product is one loan product's checklist.
type Product struct {
	Name        string
	Items       []Item
	CrossChecks []CrossCheck
	DocTypes    []string // yaml doc_types, optional
	IncomeTypes []string // yaml income_types; default gcash_statement, buyer_receipt
	SHA256      string   // hex of the file bytes
}

// BaseDocTypes is the reader's document-type list, in the Python order.
var BaseDocTypes = []string{"national_id", "other_gov_id", "land_title", "tax_declaration", "lease_agreement",
	"barangay_farmer_cert", "rsbsa_certificate", "barangay_clearance", "gcash_statement", "buyer_receipt",
	"loan_application", "other"}

var (
	products = map[string]Product{}
	docTypes []string
)

type file struct {
	Items       []Item       `yaml:"items"`
	CrossChecks []CrossCheck `yaml:"cross_checks"`
	DocTypes    []string     `yaml:"doc_types"`
	IncomeTypes []string     `yaml:"income_types"`
}

func init() {
	entries, err := files.ReadDir(".")
	if err != nil {
		panic(fmt.Sprintf("policy: %v", err))
	}
	for _, e := range entries {
		b, err := files.ReadFile(e.Name())
		if err != nil {
			panic(fmt.Sprintf("policy: %v", err))
		}
		var f file
		if err := yaml.Unmarshal(b, &f); err != nil {
			panic(fmt.Sprintf("policy: %s: %v", e.Name(), err))
		}
		name := strings.TrimSuffix(e.Name(), path.Ext(e.Name()))
		if len(f.IncomeTypes) == 0 {
			f.IncomeTypes = []string{"gcash_statement", "buyer_receipt"}
		}
		sum := sha256.Sum256(b)
		products[name] = Product{Name: name, Items: f.Items, CrossChecks: f.CrossChecks, DocTypes: f.DocTypes,
			IncomeTypes: f.IncomeTypes, SHA256: hex.EncodeToString(sum[:])}
	}
	docTypes = buildDocTypes()
}

// Get returns the product with this name.
func Get(name string) (Product, bool) {
	p, ok := products[name]
	return p, ok
}

// Names returns the product names, sorted.
func Names() []string {
	out := make([]string, 0, len(products))
	for n := range products {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Rule returns the cross-check with this id.
func (p Product) Rule(xcID string) (CrossCheck, bool) {
	for _, c := range p.CrossChecks {
		if c.ID == xcID {
			return c, true
		}
	}
	return CrossCheck{}, false
}

// Item returns the checklist item with this id.
func (p Product) Item(id string) (Item, bool) {
	for _, it := range p.Items {
		if it.ID == id {
			return it, true
		}
	}
	return Item{}, false
}

// DocTypes is BaseDocTypes without "other", then each product's own types (products in sorted
// name order, deduplicated), then "other".
func DocTypes() []string { return append([]string(nil), docTypes...) }

func buildDocTypes() []string {
	seen := map[string]bool{"other": true}
	var out []string
	for _, t := range BaseDocTypes {
		if t != "other" {
			seen[t] = true
			out = append(out, t)
		}
	}
	for _, n := range Names() {
		for _, t := range products[n].DocTypes {
			if !seen[t] {
				seen[t] = true
				out = append(out, t)
			}
		}
	}
	return append(out, "other")
}
