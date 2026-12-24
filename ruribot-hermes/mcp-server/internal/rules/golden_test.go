package rules

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"ruribot/internal/policy"
)

type fixture struct {
	ID           string          `json:"id"`
	Product      string          `json:"product"`
	Applicant    string          `json:"applicant"`
	Today        string          `json:"today"`
	Raw          [][]any         `json:"raw"`
	Docs         [][]any         `json:"docs"`
	Items        json.RawMessage `json:"items"`
	Unrecognised json.RawMessage `json:"unrecognised"`
	Extra        json.RawMessage `json:"extra"`
	Messages     map[string]string
	Lookup       json.RawMessage `json:"lookup"`
	Flags        json.RawMessage `json:"flags"`
	LoanFile     string          `json:"loan_file_markdown"`
	Recheck      json.RawMessage `json:"recheck"`
}

func loadFixture(t *testing.T, path string) fixture {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fx fixture
	if err := json.Unmarshal(b, &fx); err != nil {
		t.Fatal(err)
	}
	return fx
}

func loadSeed(t *testing.T) ([]Customer, []Loan) {
	t.Helper()
	cf, err := os.Open("../core/seed/customers.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()
	cs, err := ParseCustomersCSV(cf)
	if err != nil {
		t.Fatal(err)
	}
	lf, err := os.Open("../core/seed/loans.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer lf.Close()
	ls, err := ParseLoansCSV(lf)
	if err != nil {
		t.Fatal(err)
	}
	return cs, ls
}

var (
	citations     = []string{"[src: ", "[rule: ", "[record: "}
	decisionWords = regexp.MustCompile(`(?i)\b(approv\w*|declin\w*|recommend\w*|eligib\w*|creditworth\w*|reject\w*)\b`)
	scoreWords    = regexp.MustCompile(`(?i)\b(scor\w*|ratios?|affordab\w*|dti|capacity)\b`)
)

// loanFileProblems ports score.py loan_file_problems (hard checks 1-3).
func loanFileProblems(md string) []string {
	var out []string
	lines := strings.Split(strings.TrimSuffix(md, "\n"), "\n")
	footer := false
	var body []string
	for _, ln := range lines {
		if ln == Footer {
			footer = true
			continue
		}
		body = append(body, ln)
		if strings.HasPrefix(ln, "- ") {
			cited := false
			for _, c := range citations {
				cited = cited || strings.Contains(ln, c)
			}
			if !cited {
				out = append(out, "line without a citation: "+ln)
			}
		}
	}
	if !footer {
		out = append(out, "footer missing")
	}
	text := strings.Join(body, "\n")
	if m := decisionWords.FindString(text); m != "" {
		out = append(out, "decision word "+m)
	}
	if m := scoreWords.FindString(text); m != "" {
		out = append(out, "score/ratio word "+m)
	}
	return out
}

// firstDiff reports the first differing line of two texts.
func firstDiff(got, want string) string {
	gl, wl := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := 0; i < len(gl) || i < len(wl); i++ {
		var a, b string
		if i < len(gl) {
			a = gl[i]
		}
		if i < len(wl) {
			b = wl[i]
		}
		if a != b {
			return fmt.Sprintf("line %d:\n got: %q\nwant: %q", i+1, a, b)
		}
	}
	return "texts are equal"
}

// roundTrip marshals v and decodes it into plain JSON values.
func roundTrip(t *testing.T, v any) any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return decode(t, b)
}

func decode(t *testing.T, b []byte) any {
	t.Helper()
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// sameJSON fails with the first differing line of the two pretty-printed values.
func sameJSON(t *testing.T, what string, got, want any) {
	t.Helper()
	if reflect.DeepEqual(got, want) {
		return
	}
	g, _ := json.MarshalIndent(got, "", " ")
	w, _ := json.MarshalIndent(want, "", " ")
	gl, wl := strings.Split(string(g), "\n"), strings.Split(string(w), "\n")
	for i := 0; i < len(gl) || i < len(wl); i++ {
		var a, b string
		if i < len(gl) {
			a = gl[i]
		}
		if i < len(wl) {
			b = wl[i]
		}
		if a != b {
			t.Errorf("%s differs at line %d:\n got: %s\nwant: %s", what, i+1, a, b)
			return
		}
	}
}

func TestGolden(t *testing.T) {
	paths, err := filepath.Glob("../../testdata/golden/B*.json")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no golden fixtures: %v", err)
	}
	customers, loans := loadSeed(t)
	prev := loadFixture(t, "../../testdata/golden/B14.json")
	var prevItems []Item
	var prevFlags []Flag
	if err := json.Unmarshal(prev.Items, &prevItems); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(prev.Flags, &prevFlags); err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		fx := loadFixture(t, path)
		t.Run(fx.ID, func(t *testing.T) {
			p, ok := policy.Get(fx.Product)
			if !ok {
				t.Fatalf("no product %q", fx.Product)
			}
			today, ok := ParseDate(&fx.Today)
			if !ok {
				t.Fatalf("bad today %q", fx.Today)
			}
			if len(fx.Raw) != len(fx.Docs) {
				t.Fatalf("raw has %d docs, docs has %d", len(fx.Raw), len(fx.Docs))
			}
			var docs []NamedDoc
			for i := range fx.Raw {
				name := fx.Raw[i][0].(string)
				d := Clean(fx.Raw[i][1].(map[string]any))
				sameJSON(t, "Clean("+name+")", roundTrip(t, d), fx.Docs[i][1])
				docs = append(docs, NamedDoc{name, d})
			}

			items, unrec, extra := Evaluate(p, fx.Applicant, docs, today)
			sameJSON(t, "items", roundTrip(t, items), decode(t, fx.Items))
			sameJSON(t, "unrecognised", roundTrip(t, unrec), decode(t, fx.Unrecognised))
			sameJSON(t, "extra", roundTrip(t, extra), decode(t, fx.Extra))

			for _, lang := range []string{"en", "tl"} {
				if got := GapText(fx.Applicant, items, unrec, lang); got != fx.Messages[lang] {
					t.Errorf("GapText %s:\n got: %q\nwant: %q", lang, got, fx.Messages[lang])
				}
			}

			// (d) lookup
			var lk *Lookup
			if string(fx.Lookup) != "null" {
				l := LookupCustomer(fx.Applicant, customers, loans)
				sameJSON(t, "lookup", roundTrip(t, l), decode(t, fx.Lookup))
				lk = &l
			}

			// (e) cross-check flags
			flags := CrossCheck(p, docs, today, lk)
			sameJSON(t, "flags", roundTrip(t, flags), decode(t, fx.Flags))

			// (f) loan file, byte for byte
			md := BuildLoanFile(p, fx.Applicant, items, flags, docs, unrec, extra, lk, "GOLDEN", fx.Today)
			if md != fx.LoanFile {
				t.Errorf("loan file differs at %s", firstDiff(md, fx.LoanFile))
			}

			// (g) compliance hard checks on the Go loan file
			for _, pr := range loanFileProblems(md) {
				t.Errorf("loan file: %s", pr)
			}

			// (h) re-check against B14
			if string(fx.Recheck) != "null" {
				want := decode(t, fx.Recheck).(map[string]any)
				for _, k := range []string{"previous_case_id", "previous_created_at"} {
					delete(want, k)
				}
				sameJSON(t, "recheck", roundTrip(t, Compare(prevItems, prevFlags, items, flags)), want)
			}

			// (i) Assess
			if lk != nil {
				a := Assess(p, fx.Applicant, docs, *lk, today)
				sameJSON(t, "Assess items", roundTrip(t, a.Items), roundTrip(t, items))
				sameJSON(t, "Assess flags", roundTrip(t, a.Flags), roundTrip(t, flags))
				missing, problem := 0, 0
				for _, i := range items {
					switch i.Status {
					case "missing":
						missing++
					case "problem":
						problem++
					}
				}
				if a.Counts.Missing != missing || a.Counts.Problem != problem || a.Counts.Present != len(items)-missing-problem {
					t.Errorf("Assess counts = %+v", a.Counts)
				}
				if a.Complete != (missing == 0 && problem == 0) {
					t.Errorf("Assess complete = %v with counts %+v", a.Complete, a.Counts)
				}
				for _, lang := range []string{"en", "tl"} {
					if a.GapText[lang] != fx.Messages[lang] {
						t.Errorf("Assess gap text %s differs", lang)
					}
				}
			}
		})
	}
}

func TestNames(t *testing.T) {
	cases := []struct {
		applicant, onDoc string
		want             bool
	}{
		{"Maria Teresa Santos", "Ma. Teresa Santos", true},
		{"Juan Dela Cruz Jr.", "Juan Dela Cruz", true},
		{"Juan M. Dela Cruz", "DELA CRUZ, JUAN M.", true},
		{"Ana Bautista", "Analyn Bautista", false},
		{"Ana Bautista", "", false},
		{"J.", "Juan", false}, // no token longer than one letter
	}
	for _, c := range cases {
		if got := NamesMatch(c.applicant, c.onDoc); got != c.want {
			t.Errorf("NamesMatch(%q, %q) = %v, want %v", c.applicant, c.onDoc, got, c.want)
		}
	}
	if !NamesEqual("Juan Dela Cruz Jr.", "DELA CRUZ, JUAN") || NamesEqual("Ana Bautista", "Analyn Bautista") {
		t.Error("NamesEqual")
	}
	if k, ok := BarangayKey("Sitio Ilaya, Brgy. San Isidro, Sample Town"); !ok || k != "san isidro" {
		t.Errorf("BarangayKey = %q, %v", k, ok)
	}
	if _, ok := BarangayKey("  "); ok {
		t.Error("BarangayKey of blank should be false")
	}
}

func TestToNumberAndDates(t *testing.T) {
	str := func(s string) *string { return &s }
	for in, want := range map[any]float64{"PHP 48,500.00": 48500, "₱1,000": 1000, "1.8 ha": 1.8, 2.5: 2.5} {
		if got := ToNumber(in); got == nil || *got != want {
			t.Errorf("ToNumber(%v) = %v, want %v", in, got, want)
		}
	}
	for _, in := range []any{nil, true, "abc", "nan", "inf", "1_000", "0x10", []any{}} {
		if got := ToNumber(in); got != nil {
			t.Errorf("ToNumber(%v) = %v, want nil", in, *got)
		}
	}
	for s, ok := range map[string]bool{"2026-11-29": true, "20261129": true, "2026-02-30": false, "2026-1-9": false, "": false} {
		if _, got := ParseDate(str(s)); got != ok {
			t.Errorf("ParseDate(%q) = %v, want %v", s, got, ok)
		}
	}
	if _, ok := ParseDate(nil); ok {
		t.Error("ParseDate(nil)")
	}
}

func TestAgriPolicyMatchesReference(t *testing.T) {
	b, err := os.ReadFile("../../../../loan-file-agent/app/policy.yaml")
	if err != nil {
		t.Skip("reference policy not present")
	}
	p, ok := policy.Get("agri")
	if !ok {
		t.Fatal("agri policy not loaded")
	}
	sum := sha256.Sum256(b)
	if got := hex.EncodeToString(sum[:]); got != p.SHA256 {
		t.Errorf("agri.yaml differs from the reference policy: %s vs %s", p.SHA256, got)
	}
}
