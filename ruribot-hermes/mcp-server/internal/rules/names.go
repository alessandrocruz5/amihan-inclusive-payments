// Package rules holds the deterministic loan-file rules, ported from the Python reference.
// Plain code, no model. Exact token matching only: never fuzzy-match a customer.
package rules

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	aliases    = map[string]string{"ma": "maria", "sto": "santo", "sta": "santa"}
	suffixes   = map[string]bool{"jr": true, "sr": true, "ii": true, "iii": true, "iv": true}
	nonLetters = regexp.MustCompile(`[^a-z]+`)
	brgyWord   = regexp.MustCompile(`\b(brgy|barangay)\b`)
)

// pyIsSpace is Python's str.isspace for one rune.
func pyIsSpace(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) }

// pyStrip is Python's str.strip().
func pyStrip(s string) string { return strings.TrimFunc(s, pyIsSpace) }

// pyFields is Python's str.split() with no argument.
func pyFields(s string) []string { return strings.FieldsFunc(s, pyIsSpace) }

// asciiLower is NFKD, then drop everything that is not ASCII, then lowercase.
func asciiLower(s string) string {
	var b strings.Builder
	for _, r := range norm.NFKD.String(s) {
		if r < 0x80 {
			b.WriteRune(r)
		}
	}
	return strings.ToLower(b.String())
}

// NormTokens lowercases to ASCII, splits on non-letters, expands aliases and drops generational suffixes.
func NormTokens(name string) []string {
	out := []string{}
	for _, t := range nonLetters.Split(asciiLower(name), -1) {
		if t == "" {
			continue
		}
		if a, ok := aliases[t]; ok {
			t = a
		}
		if !suffixes[t] {
			out = append(out, t)
		}
	}
	return out
}

func longTokens(name string) map[string]bool {
	set := map[string]bool{}
	for _, t := range NormTokens(name) {
		if len(t) > 1 {
			set[t] = true
		}
	}
	return set
}

// NamesMatch: every applicant token longer than one letter appears on the document (initials ignored).
func NamesMatch(applicant, onDoc string) bool {
	if onDoc == "" {
		return false
	}
	need := longTokens(applicant)
	if len(need) == 0 {
		return false
	}
	have := longTokens(onDoc)
	for t := range need {
		if !have[t] {
			return false
		}
	}
	return true
}

// NamesEqual: same set of tokens longer than one letter (used for exact bank-record lookup).
func NamesEqual(a, b string) bool {
	sa, sb := longTokens(a), longTokens(b)
	if len(sa) == 0 || len(sa) != len(sb) {
		return false
	}
	for t := range sa {
		if !sb[t] {
			return false
		}
	}
	return true
}

// BarangayKey: "Sitio Ilaya, Brgy. San Isidro, Sample Town" -> "san isidro". false if no usable address.
func BarangayKey(addr string) (string, bool) {
	if pyStrip(addr) == "" {
		return "", false
	}
	parts := strings.Split(asciiLower(addr), ",")
	for i := range parts {
		parts[i] = pyStrip(parts[i])
	}
	part := parts[0]
	for _, p := range parts {
		if strings.Contains(p, "brgy") || strings.Contains(p, "barangay") {
			part = p
			break
		}
	}
	part = brgyWord.ReplaceAllString(strings.ReplaceAll(part, ".", " "), " ")
	key := strings.Join(pyFields(part), " ")
	return key, key != ""
}
