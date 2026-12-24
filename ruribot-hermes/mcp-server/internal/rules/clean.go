package rules

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"ruribot/internal/policy"
)

// Doc is one document as the rules see it. JSON keys match the Python keys; nulls are preserved.
type Doc struct {
	DocType         string   `json:"doc_type"`
	Legible         bool     `json:"legible"`
	LegibilityNote  string   `json:"legibility_note"`
	NameOnDocument  *string  `json:"name_on_document"`
	IssueDate       *string  `json:"issue_date"`
	ExpiryDate      *string  `json:"expiry_date"`
	Address         *string  `json:"address"`
	FarmSizeHa      *float64 `json:"farm_size_ha"`
	AmountPHP       *float64 `json:"amount_php"`
	AlterationSigns []string `json:"alteration_signs"`
}

// NamedDoc is a document with its file name. Slices of these are ordered: insertion order.
type NamedDoc struct {
	Name string
	Doc  Doc
}

var numNoise = regexp.MustCompile(`(?i)php|₱|,|hectares?|ha`)

// pyTruthy is Python truthiness for a decoded JSON value.
func pyTruthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case float64:
		return x != 0
	case int:
		return x != 0
	case int64:
		return x != 0
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	}
	return true
}

// pyStr is Python's str() for a decoded JSON value (enough for the shapes the reader returns).
func pyStr(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case string:
		return x
	case bool:
		if x {
			return "True"
		}
		return "False"
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e16 {
			return strconv.FormatFloat(x, 'f', 1, 64)
		}
		return strconv.FormatFloat(x, 'g', -1, 64)
	}
	return fmt.Sprint(v)
}

// strOrNil keeps a non-empty string as-is, otherwise nil (Python `x.get(k) or None`).
func strOrNil(v any) *string {
	if s, ok := v.(string); ok && s != "" {
		return &s
	}
	return nil
}

// ToNumber: "PHP 48,500.00", "₱1,000", "1.8 ha", 1.8 -> float; anything else -> nil.
// Divergence from Python (S12 #7): NaN, ±Inf, hex floats and "_" are rejected.
func ToNumber(v any) *float64 {
	var f float64
	switch x := v.(type) {
	case nil, bool:
		return nil
	case float64:
		f = x
	case int:
		f = float64(x)
	case int64:
		f = float64(x)
	default:
		s := pyStrip(numNoise.ReplaceAllString(pyStr(v), ""))
		if strings.ContainsAny(s, "_xXpP") {
			return nil
		}
		p, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil
		}
		f = p
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return nil
	}
	return &f
}

// Clean coerces the reader's output into the shape the rules expect (port of app.clean).
func Clean(raw map[string]any) Doc {
	t, _ := raw["doc_type"].(string)
	known := false
	for _, k := range policy.DocTypes() {
		if k == t {
			known = true
			break
		}
	}
	if !known {
		t = "other"
	}
	signs := []string{}
	if list, ok := raw["alteration_signs"].([]any); ok {
		for _, a := range list {
			if s := pyStrip(pyStr(a)); s != "" {
				signs = append(signs, s)
			}
		}
		if len(signs) > 5 {
			signs = signs[:5]
		}
	}
	note := ""
	if n := raw["legibility_note"]; pyTruthy(n) {
		note = pyStr(n)
	}
	var addr *string
	if a := raw["address"]; pyTruthy(a) {
		if s := pyStrip(pyStr(a)); s != "" {
			addr = &s
		}
	}
	return Doc{
		DocType:         t,
		Legible:         pyTruthy(raw["legible"]),
		LegibilityNote:  note,
		NameOnDocument:  strOrNil(raw["name_on_document"]),
		IssueDate:       strOrNil(raw["issue_date"]),
		ExpiryDate:      strOrNil(raw["expiry_date"]),
		Address:         addr,
		FarmSizeHa:      ToNumber(raw["farm_size_ha"]),
		AmountPHP:       ToNumber(raw["amount_php"]),
		AlterationSigns: signs,
	}
}

// ParseDate accepts 2006-01-02 and 20060102 only (S12 #8; Python 3.11+ accepts more forms).
// The result is a civil date at 00:00 UTC.
func ParseDate(s *string) (time.Time, bool) {
	if s == nil {
		return time.Time{}, false
	}
	for _, layout := range []string{"2006-01-02", "20060102"} {
		if len(*s) == len(layout) {
			if t, err := time.Parse(layout, *s); err == nil {
				return t, true
			}
		}
	}
	return time.Time{}, false
}
