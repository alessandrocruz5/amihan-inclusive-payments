package store_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"ruribot/internal/store"
)

const day = 24 * time.Hour

func TestPurge(t *testing.T) {
	ctx := context.Background()
	s, clk := openAt(t, t0)
	coreBefore := coreCount(t, s)

	// At T: case A (tg 1) with a document, a packet, a more_info decision, a notification, consent and audit.
	if _, err := s.AddConsent(ctx, 1, "v1"); err != nil {
		t.Fatal(err)
	}
	a := submitted(t, s, 1)
	if _, err := s.Decide(ctx, decision(a.CaseNo, "more_info", 1)); err != nil {
		t.Fatal(err)
	}
	if err := s.AddNotification(ctx, store.Notification{CaseID: a.ID, ChatID: 1, Bot: "customer", Kind: "decided",
		Body: "x", Status: "logged"}); err != nil {
		t.Fatal(err)
	}
	if err := s.AddAudit(ctx, store.Audit{Endpoint: "customer", Tool: "get_my_status", Actor: "tg:1",
		CaseNo: a.CaseNo, Args: json.RawMessage(`{}`), OK: true}); err != nil {
		t.Fatal(err)
	}

	// At T+20 d: case B (tg 2) with a document and consent, and an audit row.
	clk.add(20 * day)
	if _, err := s.AddConsent(ctx, 2, "v1"); err != nil {
		t.Fatal(err)
	}
	b := mustCase(t, s, 2)
	bDoc := mustDoc(t, s, b.ID)
	if err := s.AddAudit(ctx, store.Audit{Endpoint: "customer", Tool: "upload_document", Actor: "tg:2",
		CaseNo: b.CaseNo, Args: json.RawMessage(`{}`), OK: true}); err != nil {
		t.Fatal(err)
	}

	aRowsBefore := childCounts(t, s, a.ID)
	for table, n := range aRowsBefore {
		if n == 0 {
			t.Fatalf("setup: case A has no %s rows", table)
		}
	}

	// T+29 d: nothing is old enough.
	clk.add(9 * day)
	if pc := mustPurge(t, s); pc != (store.PurgeCounts{}) {
		t.Fatalf("purge at T+29d = %+v", pc)
	}
	if got := childCounts(t, s, a.ID); !equalCounts(got, aRowsBefore) {
		t.Fatalf("case A changed at T+29d: %v, was %v", got, aRowsBefore)
	}

	// T+31 d: A and everything under it go; B stays.
	clk.add(2 * day)
	pc := mustPurge(t, s)
	if pc.Cases != 1 || pc.Audit < 2 || pc.Consents != 1 {
		t.Fatalf("purge at T+31d = %+v", pc)
	}
	for table, n := range childCounts(t, s, a.ID) {
		if n != 0 {
			t.Errorf("case A still has %d %s rows", n, table)
		}
	}
	if _, err := s.GetCase(ctx, a.CaseNo); err == nil {
		t.Error("case A still exists")
	}
	if ok, _ := s.HasConsent(ctx, 1, "v1"); ok {
		t.Error("A's consent survived")
	}
	if rows, _ := s.AuditForCase(ctx, a.CaseNo); len(rows) != 0 {
		t.Errorf("A's audit rows survived: %d", len(rows))
	}
	if n := countWhere(t, s, "SELECT count(*) FROM audit WHERE at < $1", t0.Add(day)); n != 0 {
		t.Errorf("%d audit rows from T survived", n)
	}

	if got, err := s.GetCase(ctx, b.CaseNo); err != nil || got.ID != b.ID {
		t.Errorf("case B = %+v, %v", got, err)
	}
	if _, bb, err := s.DocumentFile(ctx, b.ID, bDoc.FileLabel); err != nil || !bytes.Equal(bb, newDoc("image/png").Bytes) {
		t.Errorf("B's document bytes = %v, %v", bb, err)
	}
	if ok, _ := s.HasConsent(ctx, 2, "v1"); !ok {
		t.Error("B's consent was deleted")
	}
	if rows, _ := s.AuditForCase(ctx, b.CaseNo); len(rows) != 1 {
		t.Errorf("B's T+20d audit rows = %d, want 1", len(rows))
	}
	if got := coreCount(t, s); got != coreBefore {
		t.Errorf("core rows %d, was %d", got, coreBefore)
	}

	// Again at T+31 d: nothing left to delete.
	if pc := mustPurge(t, s); pc != (store.PurgeCounts{}) {
		t.Errorf("second purge = %+v", pc)
	}
}

func TestPurgeEmpty(t *testing.T) {
	s, _ := openAt(t, t0)
	if pc := mustPurge(t, s); pc != (store.PurgeCounts{}) {
		t.Errorf("purge on empty schema = %+v", pc)
	}
}

func mustPurge(t *testing.T, s *store.Store) store.PurgeCounts {
	t.Helper()
	pc, err := s.Purge(context.Background())
	if err != nil {
		t.Fatalf("Purge: %v", err)
	}
	return pc
}

// childCounts counts case caseID's rows in every table that hangs off it.
func childCounts(t *testing.T, s *store.Store, caseID int64) map[string]int {
	t.Helper()
	q := map[string]string{
		"cases":          "SELECT count(*) FROM cases WHERE id = $1",
		"documents":      "SELECT count(*) FROM documents WHERE case_id = $1",
		"document_files": "SELECT count(*) FROM document_files f JOIN documents d ON d.id = f.document_id WHERE d.case_id = $1",
		"packets":        "SELECT count(*) FROM packets WHERE case_id = $1",
		"decisions":      "SELECT count(*) FROM decisions WHERE case_id = $1",
		"timeline":       "SELECT count(*) FROM timeline WHERE case_id = $1",
		"notifications":  "SELECT count(*) FROM notifications WHERE case_id = $1",
	}
	out := map[string]int{}
	for table, sql := range q {
		out[table] = countWhere(t, s, sql, caseID)
	}
	return out
}

func equalCounts(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func coreCount(t *testing.T, s *store.Store) int {
	t.Helper()
	cs, ls, _, err := s.Core(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return len(cs) + len(ls)
}

func countWhere(t *testing.T, s *store.Store, sql string, args ...any) int {
	t.Helper()
	n, err := s.Count(context.Background(), sql, args...)
	if err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}
