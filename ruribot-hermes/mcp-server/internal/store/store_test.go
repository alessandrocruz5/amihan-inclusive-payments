package store_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"sync"
	"testing"
	"time"

	"ruribot/internal/core"
	"ruribot/internal/rules"
	"ruribot/internal/store"
	"ruribot/internal/store/storetest"
)

var manila = time.FixedZone("Asia/Manila", 8*3600)

// t0 is 2026-12-22 10:00 Manila.
var t0 = time.Date(2026, 12, 22, 10, 0, 0, 0, manila)

// clock is a settable test clock.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func openAt(t *testing.T, at time.Time) (*store.Store, *clock) {
	t.Helper()
	s := storetest.Open(t)
	c := &clock{t: at}
	s.SetClock(c.now)
	return s, c
}

func ptr[T any](v T) *T { return &v }

func newDoc(mediaType string) store.NewDocument {
	return store.NewDocument{
		Raw:    map[string]any{"doc_type": "valid_id", "legible": true},
		Fields: rules.Doc{DocType: "valid_id", Legible: true, NameOnDocument: ptr("Juan Dela Paz")},
		Source: "reader", ReaderModel: "claude-haiku-5-5", PromptSHA256: "abc", MediaType: mediaType,
		Bytes: []byte("bytes-" + mediaType),
	}
}

func mustCase(t *testing.T, s *store.Store, tg int64) store.Case {
	t.Helper()
	c, err := s.CreateCase(context.Background(), tg, "agri_production", "Juan Dela Paz", "tl", 30)
	if err != nil {
		t.Fatalf("CreateCase(%d): %v", tg, err)
	}
	return c
}

func mustDoc(t *testing.T, s *store.Store, caseID int64) store.Document {
	t.Helper()
	d, err := s.AddDocument(context.Background(), caseID, newDoc("image/png"))
	if err != nil {
		t.Fatalf("AddDocument: %v", err)
	}
	return d
}

func steps(t *testing.T, s *store.Store, caseID int64) []string {
	t.Helper()
	ev, err := s.Timeline(context.Background(), caseID)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, len(ev))
	for i, e := range ev {
		out[i] = e.Step
	}
	return out
}

func TestCreateCase(t *testing.T) {
	s, _ := openAt(t, t0)
	c := mustCase(t, s, 1001)
	if !regexp.MustCompile(`^LF-2612-\d{4}$`).MatchString(c.CaseNo) {
		t.Errorf("case_no = %q", c.CaseNo)
	}
	if got := c.ManilaDate.Format("2006-01-02"); got != "2026-12-22" {
		t.Errorf("manila_date = %s", got)
	}
	if c.Status != "collecting" || !c.CreatedAt.Equal(t0) {
		t.Errorf("status %q, created_at %v", c.Status, c.CreatedAt)
	}
	ev, err := s.Timeline(context.Background(), c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(ev) != 1 || ev[0].Step != "case_opened" || ev[0].Actor != "tg:1001" || !ev[0].At.Equal(t0) {
		t.Fatalf("timeline = %+v", ev)
	}
	var detail map[string]string
	if err := json.Unmarshal(ev[0].Detail, &detail); err != nil || detail["product"] != "agri_production" {
		t.Errorf("detail = %s", ev[0].Detail)
	}
	for name, f := range map[string]func() (store.Case, error){
		"GetCase":       func() (store.Case, error) { return s.GetCase(context.Background(), c.CaseNo) },
		"OpenCaseFor":   func() (store.Case, error) { return s.OpenCaseFor(context.Background(), 1001) },
		"LatestCaseFor": func() (store.Case, error) { return s.LatestCaseFor(context.Background(), 1001) },
	} {
		got, err := f()
		if err != nil || got.ID != c.ID {
			t.Errorf("%s = %+v, %v", name, got, err)
		}
	}
	if _, err := s.GetCase(context.Background(), "LF-0000-0000"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("GetCase(missing) = %v", err)
	}
	if _, err := s.OpenCaseFor(context.Background(), 9); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("OpenCaseFor(missing) = %v", err)
	}
	if _, err := s.LatestCaseFor(context.Background(), 9); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("LatestCaseFor(missing) = %v", err)
	}
}

func TestOneOpenCasePerUser(t *testing.T) {
	ctx := context.Background()
	s, _ := openAt(t, t0)
	c := mustCase(t, s, 1)
	if _, err := s.CreateCase(ctx, 1, "agri_production", "X", "en", 30); !errors.Is(err, store.ErrOpenCaseExists) {
		t.Fatalf("second CreateCase = %v", err)
	}
	if err := s.Withdraw(ctx, c.ID, "tg:1"); err != nil {
		t.Fatal(err)
	}
	if err := s.Withdraw(ctx, c.ID, "tg:1"); !errors.Is(err, store.ErrWrongStatus) {
		t.Errorf("Withdraw twice = %v", err)
	}
	if got := steps(t, s, c.ID); !reflect.DeepEqual(got, []string{"case_opened", "withdrawn"}) {
		t.Errorf("timeline = %v", got)
	}
	c2 := mustCase(t, s, 1)
	latest, err := s.LatestCaseFor(ctx, 1)
	if err != nil || latest.ID != c2.ID {
		t.Errorf("LatestCaseFor = %+v, %v", latest, err)
	}
}

func TestOneOpenCaseConcurrent(t *testing.T) {
	s, _ := openAt(t, t0)
	ok, other := concurrently(10, func(i int) error {
		_, err := s.CreateCase(context.Background(), 77, "agri_production", "X", "en", 30)
		if errors.Is(err, store.ErrOpenCaseExists) {
			return errExpected
		}
		return err
	})
	if ok != 1 || other != nil {
		t.Fatalf("successes = %d, unexpected error = %v", ok, other)
	}
}

var errExpected = errors.New("expected refusal")

// concurrently runs f(0..n-1) at once and returns the number of nil results and the first error
// that isn't errExpected.
func concurrently(n int, f func(i int) error) (int, error) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	var other error
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			err := f(i)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case !errors.Is(err, errExpected) && other == nil:
				other = err
			}
		}(i)
	}
	close(start)
	wg.Wait()
	return ok, other
}

func TestDailyCap(t *testing.T) {
	ctx := context.Background()
	s, clk := openAt(t, t0)
	for tg := int64(1); tg <= 2; tg++ {
		if _, err := s.CreateCase(ctx, tg, "agri_production", "X", "en", 2); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.CreateCase(ctx, 3, "agri_production", "X", "en", 2); !errors.Is(err, store.ErrDailyCap) {
		t.Fatalf("third case = %v", err)
	}
	clk.add(24 * time.Hour)
	c, err := s.CreateCase(ctx, 3, "agri_production", "X", "en", 2)
	if err != nil {
		t.Fatalf("next day = %v", err)
	}
	if got := c.ManilaDate.Format("2006-01-02"); got != "2026-12-23" {
		t.Errorf("manila_date = %s", got)
	}
}

func TestDailyCapConcurrent(t *testing.T) {
	s, _ := openAt(t, t0)
	ok, other := concurrently(10, func(i int) error {
		_, err := s.CreateCase(context.Background(), int64(100+i), "agri_production", "X", "en", 3)
		if errors.Is(err, store.ErrDailyCap) {
			return errExpected
		}
		return err
	})
	if ok != 3 || other != nil {
		t.Fatalf("successes = %d, unexpected error = %v", ok, other)
	}
}

func TestDocuments(t *testing.T) {
	ctx := context.Background()
	s, _ := openAt(t, t0)
	c := mustCase(t, s, 1)

	withNulls := store.NewDocument{
		Raw: map[string]any{"doc_type": "rsbsa", "farm_size_ha": nil},
		Fields: rules.Doc{DocType: "rsbsa", Legible: false, LegibilityNote: "blurred", NameOnDocument: nil,
			IssueDate: ptr("2026-01-02"), FarmSizeHa: ptr(1.5), AmountPHP: nil, AlterationSigns: []string{}},
		Source: "reader", MediaType: "image/png", Bytes: []byte{0x89, 'P', 'N', 'G', 0, 1, 2},
	}
	d1, err := s.AddDocument(ctx, c.ID, withNulls)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := s.AddDocument(ctx, c.ID, newDoc("image/jpeg"))
	if err != nil {
		t.Fatal(err)
	}
	if d1.FileLabel != "doc-01.png" || d2.FileLabel != "doc-02.jpg" {
		t.Errorf("labels = %q, %q", d1.FileLabel, d2.FileLabel)
	}
	if d1.SizeBytes != 7 || len(d1.FileSHA256) != 64 {
		t.Errorf("size %d, sha %q", d1.SizeBytes, d1.FileSHA256)
	}

	docs, err := s.Documents(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 2 || docs[0].ID != d1.ID || docs[1].ID != d2.ID {
		t.Fatalf("Documents = %+v", docs)
	}
	if !reflect.DeepEqual(docs[0].Fields, withNulls.Fields) {
		t.Errorf("fields round-trip:\n got %+v\nwant %+v", docs[0].Fields, withNulls.Fields)
	}
	if !reflect.DeepEqual(docs[0].Raw, withNulls.Raw) {
		t.Errorf("raw round-trip: got %v", docs[0].Raw)
	}
	if docs[0].FileSHA256 != d1.FileSHA256 || docs[0].MediaType != "image/png" || !docs[0].CreatedAt.Equal(t0) {
		t.Errorf("document = %+v", docs[0])
	}

	mt, b, err := s.DocumentFile(ctx, c.ID, "doc-01.png")
	if err != nil || mt != "image/png" || !bytes.Equal(b, withNulls.Bytes) {
		t.Errorf("DocumentFile = %q, %v, %v", mt, b, err)
	}
	if _, _, err := s.DocumentFile(ctx, c.ID, "doc-99.png"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("DocumentFile(missing) = %v", err)
	}

	for i := 3; i <= store.MaxDocsPerCase; i++ {
		mustDoc(t, s, c.ID)
	}
	if _, err := s.AddDocument(ctx, c.ID, newDoc("image/png")); !errors.Is(err, store.ErrDocCap) {
		t.Errorf("21st document = %v", err)
	}
	if _, err := s.AddDocument(ctx, c.ID, newDoc("text/plain")); err == nil {
		t.Error("unsupported media type accepted")
	}
	ev, err := s.Timeline(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	var detail map[string]any
	if err := json.Unmarshal(ev[1].Detail, &detail); err != nil {
		t.Fatal(err)
	}
	if ev[1].Step != "document_added" || detail["file_label"] != "doc-01.png" || detail["doc_type"] != "rsbsa" ||
		detail["legible"] != false {
		t.Errorf("document_added = %s %s", ev[1].Step, ev[1].Detail)
	}

	c2 := mustCase(t, s, 2)
	mustDoc(t, s, c2.ID)
	if _, err := s.Submit(ctx, c2.ID, "# file"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDocument(ctx, c2.ID, newDoc("image/png")); !errors.Is(err, store.ErrWrongStatus) {
		t.Errorf("AddDocument on in_review = %v", err)
	}
	if _, err := s.AddDocument(ctx, 999999, newDoc("image/png")); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("AddDocument on missing case = %v", err)
	}
}

func TestSubmit(t *testing.T) {
	ctx := context.Background()
	s, clk := openAt(t, t0)
	c := mustCase(t, s, 1)
	mustDoc(t, s, c.ID)
	if p, err := s.LatestPacket(ctx, c.ID); p != nil || err != nil {
		t.Fatalf("LatestPacket before submit = %v, %v", p, err)
	}
	clk.add(time.Minute)
	v, err := s.Submit(ctx, c.ID, "# file v1")
	if err != nil || v != 1 {
		t.Fatalf("Submit = %d, %v", v, err)
	}
	got, err := s.GetCase(ctx, c.CaseNo)
	if err != nil || got.Status != "in_review" || got.SubmittedAt == nil || !got.SubmittedAt.Equal(t0.Add(time.Minute)) {
		t.Fatalf("case after submit = %+v, %v", got, err)
	}
	p, err := s.LatestPacket(ctx, c.ID)
	if err != nil || p == nil || p.Version != 1 || p.Markdown != "# file v1" || len(p.SHA256) != 64 {
		t.Fatalf("LatestPacket = %+v, %v", p, err)
	}
	if _, err := s.Submit(ctx, c.ID, "# again"); !errors.Is(err, store.ErrWrongStatus) {
		t.Errorf("second Submit = %v", err)
	}
	if got := steps(t, s, c.ID); !reflect.DeepEqual(got, []string{"case_opened", "document_added", "submitted"}) {
		t.Errorf("timeline = %v", got)
	}
}

func decision(caseNo, kind string, version int) store.NewDecision {
	return store.NewDecision{CaseNo: caseNo, Decision: kind, TellerName: "Teller One", Reason: "ok",
		InitDataHash: "h", TellerTgID: 555, PacketVersion: version,
		AuditArgs: json.RawMessage(fmt.Sprintf(`{"case_no":%q,"decision":%q}`, caseNo, kind))}
}

func submitted(t *testing.T, s *store.Store, tg int64) store.Case {
	t.Helper()
	c := mustCase(t, s, tg)
	mustDoc(t, s, c.ID)
	if _, err := s.Submit(context.Background(), c.ID, "# file"); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestDecideApprove(t *testing.T) {
	ctx := context.Background()
	s, _ := openAt(t, t0)
	c := submitted(t, s, 1)
	got, err := s.Decide(ctx, decision(c.CaseNo, "approve", 1))
	if err != nil || got.Status != "approved" || got.DecidedAt == nil || !got.DecidedAt.Equal(t0) {
		t.Fatalf("Decide = %+v, %v", got, err)
	}
	ds, err := s.Decisions(ctx, c.ID)
	if err != nil || len(ds) != 1 {
		t.Fatalf("Decisions = %+v, %v", ds, err)
	}
	p, _ := s.LatestPacket(ctx, c.ID)
	if ds[0].Decision != "approve" || ds[0].TellerTgID != 555 || ds[0].PacketVersion != 1 ||
		ds[0].PacketSHA256 != p.SHA256 || ds[0].RequestedItems == nil || len(ds[0].RequestedItems) != 0 {
		t.Errorf("decision = %+v", ds[0])
	}
	audit, err := s.AuditForCase(ctx, c.CaseNo)
	if err != nil || len(audit) != 1 {
		t.Fatalf("AuditForCase = %+v, %v", audit, err)
	}
	a := audit[0]
	if a.Tool != "decide" || a.Endpoint != "miniapp" || a.Actor != "tg:555" || !a.OK || a.CaseNo != c.CaseNo ||
		a.Result != nil {
		t.Errorf("audit = %+v", a)
	}
	var args map[string]string
	if err := json.Unmarshal(a.Args, &args); err != nil || args["decision"] != "approve" {
		t.Errorf("audit args = %s", a.Args)
	}
	ev, _ := s.Timeline(ctx, c.ID)
	last := ev[len(ev)-1]
	var detail map[string]any
	_ = json.Unmarshal(last.Detail, &detail)
	if last.Step != "decided" || last.Actor != "tg:555" || detail["decision"] != "approve" ||
		detail["packet_version"] != float64(1) || detail["by"] != "tg:555" {
		t.Errorf("decided event = %+v %s", last, last.Detail)
	}
	if _, err := s.Decide(ctx, decision(c.CaseNo, "decline", 1)); !errors.Is(err, store.ErrWrongStatus) {
		t.Errorf("Decide again = %v", err)
	}
	if _, err := s.Decide(ctx, decision("LF-0000-0000", "approve", 1)); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Decide missing = %v", err)
	}
	if err := s.Withdraw(ctx, c.ID, "tg:1"); !errors.Is(err, store.ErrWrongStatus) {
		t.Errorf("Withdraw approved = %v", err)
	}
}

func TestMoreInfoCycle(t *testing.T) {
	ctx := context.Background()
	s, clk := openAt(t, t0)
	c := submitted(t, s, 2)
	d := decision(c.CaseNo, "more_info", 1)
	d.RequestedItems = []string{"valid_id", "rsbsa"}
	got, err := s.Decide(ctx, d)
	if err != nil || got.Status != "more_info" {
		t.Fatalf("more_info = %+v, %v", got, err)
	}
	if _, err := s.Submit(ctx, c.ID, "# v2"); !errors.Is(err, store.ErrNoNewDocument) {
		t.Fatalf("Submit without new document = %v", err)
	}
	clk.add(time.Minute)
	mustDoc(t, s, c.ID)
	v, err := s.Submit(ctx, c.ID, "# v2")
	if err != nil || v != 2 {
		t.Fatalf("resubmit = %d, %v", v, err)
	}
	if _, err := s.Decide(ctx, decision(c.CaseNo, "approve", 1)); !errors.Is(err, store.ErrStaleVersion) {
		t.Fatalf("Decide stale = %v", err)
	}
	if got, err := s.Decide(ctx, decision(c.CaseNo, "decline", 2)); err != nil || got.Status != "declined" {
		t.Fatalf("Decide v2 = %+v, %v", got, err)
	}
	ds, err := s.Decisions(ctx, c.ID)
	if err != nil || len(ds) != 2 || ds[0].Decision != "more_info" || ds[1].Decision != "decline" ||
		!reflect.DeepEqual(ds[0].RequestedItems, []string{"valid_id", "rsbsa"}) {
		t.Errorf("Decisions = %+v, %v", ds, err)
	}
}

func TestDecideConcurrent(t *testing.T) {
	s, _ := openAt(t, t0)
	c := submitted(t, s, 3)
	kinds := []string{"approve", "decline"}
	ok, other := concurrently(2, func(i int) error {
		_, err := s.Decide(context.Background(), decision(c.CaseNo, kinds[i], 1))
		if errors.Is(err, store.ErrWrongStatus) {
			return errExpected
		}
		return err
	})
	if ok != 1 || other != nil {
		t.Fatalf("successes = %d, unexpected error = %v", ok, other)
	}
	ds, _ := s.Decisions(context.Background(), c.ID)
	audit, _ := s.AuditForCase(context.Background(), c.CaseNo)
	if len(ds) != 1 || len(audit) != 1 {
		t.Errorf("decisions %d, audit rows %d", len(ds), len(audit))
	}
}

func TestConsent(t *testing.T) {
	ctx := context.Background()
	s, clk := openAt(t, t0)
	if ok, err := s.HasConsent(ctx, 1, "v1"); ok || err != nil {
		t.Fatalf("HasConsent before = %v, %v", ok, err)
	}
	at1, err := s.AddConsent(ctx, 1, "v1")
	if err != nil || !at1.Equal(t0) {
		t.Fatalf("AddConsent = %v, %v", at1, err)
	}
	clk.add(time.Hour)
	at2, err := s.AddConsent(ctx, 1, "v1")
	if err != nil || !at2.Equal(at1) {
		t.Errorf("AddConsent again = %v, %v", at2, err)
	}
	if ok, err := s.HasConsent(ctx, 1, "v1"); !ok || err != nil {
		t.Errorf("HasConsent = %v, %v", ok, err)
	}
	if ok, _ := s.HasConsent(ctx, 1, "v2"); ok {
		t.Error("HasConsent(v2) = true")
	}
}

func TestImportCore(t *testing.T) {
	ctx := context.Background()
	s, clk := openAt(t, t0)
	wantC, wantL, err := core.Seed()
	if err != nil {
		t.Fatal(err)
	}
	first, err := s.ImportCore(ctx, wantC, wantL) // storetest's import ran on the real clock
	if err != nil {
		t.Fatal(err)
	}
	clk.add(time.Hour)
	asOf, err := s.ImportCore(ctx, wantC, wantL)
	if err != nil || !asOf.Equal(t0.Add(time.Hour)) {
		t.Fatalf("ImportCore = %v, %v", asOf, err)
	}
	cs, ls, got, err := s.Core(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cs, wantC) || !reflect.DeepEqual(ls, wantL) {
		t.Errorf("Core rows differ from the seed: %d/%d customers, %d/%d loans", len(cs), len(wantC), len(ls), len(wantL))
	}
	if !got.Equal(asOf) || !got.After(first) {
		t.Errorf("as_of = %v (first %v)", got, first)
	}
}

func TestAuditAndTimelineOrder(t *testing.T) {
	ctx := context.Background()
	s, _ := openAt(t, t0) // the clock is frozen: order must come from insertion, not time
	c := mustCase(t, s, 1)
	for i := 0; i < 5; i++ {
		if err := s.AddEvent(ctx, c.ID, "notified", "system", map[string]int{"n": i}); err != nil {
			t.Fatal(err)
		}
		if err := s.AddAudit(ctx, store.Audit{Endpoint: "customer", Tool: fmt.Sprintf("t%d", i), Actor: "tg:1",
			CaseNo: c.CaseNo, Args: json.RawMessage(`{}`), Result: json.RawMessage(`{"ok":1}`), OK: i%2 == 0,
			Error: map[bool]string{true: "", false: "boom"}[i%2 == 0]}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.AddAudit(ctx, store.Audit{Endpoint: "system", Tool: "startup", Actor: "system"}); err != nil {
		t.Fatalf("AddAudit without case or args: %v", err)
	}
	ev, err := s.Timeline(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	for i, e := range ev[1:] {
		var d map[string]int
		if err := json.Unmarshal(e.Detail, &d); err != nil || d["n"] != i {
			t.Errorf("event %d detail = %s", i, e.Detail)
		}
	}
	audit, err := s.AuditForCase(ctx, c.CaseNo)
	if err != nil || len(audit) != 5 {
		t.Fatalf("AuditForCase = %d rows, %v", len(audit), err)
	}
	for i, a := range audit {
		if a.Tool != fmt.Sprintf("t%d", i) || a.OK != (i%2 == 0) || !a.At.Equal(t0) {
			t.Errorf("audit %d = %+v", i, a)
		}
	}
	if err := s.AddNotification(ctx, store.Notification{CaseID: c.ID, ChatID: 1, Bot: "customer", Kind: "decided",
		Body: "x", Status: "logged"}); err != nil {
		t.Errorf("AddNotification: %v", err)
	}
}

func TestListCases(t *testing.T) {
	ctx := context.Background()
	s, _ := openAt(t, t0)
	a := mustCase(t, s, 1)
	b := submitted(t, s, 2)
	cc := mustCase(t, s, 3)
	all, err := s.ListCases(ctx, nil, 0)
	if err != nil || len(all) != 3 || all[0].ID != a.ID || all[2].ID != cc.ID {
		t.Fatalf("ListCases(all) = %+v, %v", all, err)
	}
	rev, err := s.ListCases(ctx, []string{"in_review"}, 10)
	if err != nil || len(rev) != 1 || rev[0].ID != b.ID {
		t.Errorf("ListCases(in_review) = %+v, %v", rev, err)
	}
	two, err := s.ListCases(ctx, []string{}, 2)
	if err != nil || len(two) != 2 {
		t.Errorf("ListCases(limit 2) = %d, %v", len(two), err)
	}
}
