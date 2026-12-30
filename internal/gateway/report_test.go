package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http/httptest"
	"os"
	"stratos/internal/budgets"
	"stratos/internal/storage"
	"testing"
	"time"
)

func TestUsageReport(t *testing.T) {
	ctx := context.Background()
	var db *pgxpool.Pool
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		var e error
		db, e = pgxpool.New(ctx, url)
		if e != nil {
			t.Fatal(e)
		}
		defer db.Close()
	}
	book := budgets.New(db, 100000)
	s := New(book)
	stamp := time.Date(2026, 1, 31, 23, 59, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		id := fmt.Sprintf("billing-%d", i)
		v := Event{ID: id, At: stamp.Add(time.Duration(i) * time.Minute), Model: "A", Provider: "Atlas", Project: "assembly", Credential: "key-1", Cost: 3, Reserved: 9, Confirmed: i != 2, Attempt: 1}
		v.Usage.Input = 2
		v.Usage.Output = 1
		v.Usage.Details.Cached = 1
		if err := book.Reserve("primary", id+"-1", 9); err != nil {
			t.Fatal(err)
		}
		for j := 0; j < 2; j++ {
			if err := book.Settle("primary", id+"-1", 3, v); err != nil {
				t.Fatal(err)
			}
		}
	}
	if db != nil {
		sql, e := os.ReadFile("../../migrations/002.sql")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = db.Exec(ctx, string(sql)); e != nil {
			t.Fatal(e)
		}
		s = New(budgets.New(db, 100000))
	}
	for _, tc := range []struct {
		query     string
		status, n int
	}{{"", 200, 2}, {"?group=month", 200, 2}, {"?from=2026-02-01&until=2026-02-02", 200, 1}, {"?until=2025-01-01", 200, 0}, {"?group=year", 400, 0}, {"?from=invalid", 400, 0}, {"?from=2026-01-01&until=2026-01-01", 400, 0}} {
		r := httptest.NewRequest("GET", "/api/v1/costs"+tc.query, nil)
		r.Header.Set("Authorization", "Bearer demo-admin")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("%s: %d %s", tc.query, w.Code, w.Body.String())
		}
		if w.Code != 200 {
			continue
		}
		var x struct{ Data []storage.UsageReportRow }
		if e := json.Unmarshal(w.Body.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		var selected []storage.UsageReportRow
		for _, row := range x.Data {
			if row.Project == "assembly" {
				selected = append(selected, row)
			}
		}
		x.Data = selected
		if len(x.Data) != tc.n {
			t.Fatal(w.Body.String())
		}
		if tc.n > 0 {
			a := x.Data[0]
			if a.Attempts != 2 || a.Cost != 6 || a.ConfirmedCost != 3 || a.Reserved != 18 || a.InputTokens != 4 || a.OutputTokens != 2 || a.CachedTokens != 2 || a.Project != "assembly" || tc.query == "?group=month" && a.Period != "2026-02" {
				t.Fatal(a)
			}
		}
	}
}
func TestUsageOutlivesWindow(t *testing.T) {
	b := budgets.New(nil, 1000)
	for i := 0; i < 501; i++ {
		id := fmt.Sprint(i)
		if b.Reserve("primary", id, 1) != nil || b.Settle("primary", id, 1, Event{Cost: 1, At: time.Now()}) != nil {
			t.Fatal(i)
		}
	}
	a, _ := b.Get("primary")
	rows, e := b.Report(context.Background(), time.Time{}, time.Now().UTC().AddDate(0, 0, 1), true)
	var n int64
	for _, r := range rows {
		n += r.Cost
	}
	if e != nil || n != 501 || len(a.Events) != 500 {
		t.Fatal(n, e)
	}
}

func TestArchiveFailureKeepsReservation(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	b := budgets.New(db, 100)
	if e = b.Reserve("rollback", "attempt", 100); e != nil {
		t.Fatal(e)
	}
	// Force an insertion conflict to verify that the ledger cannot commit on its own.
	_, e = db.Exec(ctx, "insert into usage_events values ('rollback','attempt',now(),0,'{}')")
	if e != nil {
		t.Fatal(e)
	}
	if b.Settle("rollback", "attempt", 20, Event{Cost: 20, At: time.Now()}) == nil {
		t.Fatal("expected insertion conflict")
	}
	a, e := b.Get("rollback")
	if e != nil || a.Held != 100 || a.Spent != 0 || len(a.Events) != 0 {
		t.Fatal(a, e)
	}
}
