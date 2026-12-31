package gateway

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http/httptest"
	"net/url"
	"os"
	"stratos/internal/budgets"
	"stratos/internal/evaluation"
	"strings"
	"testing"
	"time"
)

func TestShadowReport(t *testing.T) {
	s := New(budgets.New(nil, 1000000))
	const run = "12345678123456781234567812345678"
	request := func(method, path, key, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/api/v1/evaluations"+path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+key)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		s.Wait()
		return w
	}
	const body = `{"model":"mock-pro","messages":[{"role":"user","content":"private redaction sentinel"}],"response_format":{"type":"json_object"}}`
	if w := request("POST", "?run=bad", "demo-admin", body); w.Code != 400 || s.Models()[0].Calls != 0 {
		t.Fatal(w.Code)
	}
	if w := request("GET", "/comparisons", "demo", ""); w.Code != 401 {
		t.Fatal(w.Code)
	}
	for _, q := range []string{body, strings.Replace(body, `,"response_format":{"type":"json_object"}`, "", 1)} {
		if w := request("POST", "?run="+run, "demo-admin", q); w.Code != 200 {
			t.Fatal(w.Body.String())
		}
	}
	// Drop the corresponding primary records from the explorer.
	for i := 0; i < 500; i++ {
		if e := s.Book.Reserve("primary", "rotate", 1); e != nil {
			t.Fatal(e)
		}
		if e := s.Book.Settle("primary", "rotate", 0, Event{}); e != nil {
			t.Fatal(e)
		}
	}
	w := request("GET", "/comparisons?run="+run, "demo-admin", "")
	if w.Code != 200 || strings.Contains(w.Body.String(), "sentinel") || strings.Contains(w.Body.String(), "STRATOS mock") {
		t.Fatal(w.Body.String())
	}
	var report comparisonReport
	if e := json.Unmarshal(w.Body.Bytes(), &report); e != nil {
		t.Fatal(e)
	}
	if report.Summary.Pairs != 2 || report.Summary.Checked != 1 || report.Summary.Passed != 1 || len(report.Runs) != 1 || report.Data[0].Shadow.Input != 1 || report.Data[0].Primary.Input != 3 {
		t.Fatal(report)
	}
	if !strings.Contains(request("GET", "/comparisons?direction=missing", "demo-admin", "").Body.String(), `"Pairs":0`) {
		t.Fatal("direction filter ignored")
	}
}
func TestComparisonSkipsLegacyAndDuplicateAttempts(t *testing.T) {
	p := &evaluation.Pair{Run: "a", ID: "request", Shadow: evaluation.Measurement{Status: "ok"}}
	r := comparisons([]Event{{ID: "request", Comparison: p}, {ID: "request", Comparison: p}, {ID: "legacy"}}, "", "")
	if r.Summary.Pairs != 1 || r.Legacy != 1 || r.Summary.Checked != 0 {
		t.Fatal(r)
	}
}

func shadowReport(t *testing.T, s *Server, q url.Values) (comparisonReport, int) {
	t.Helper()
	r := httptest.NewRequest("GET", "/api/v1/evaluations/comparisons?"+q.Encode(), nil)
	r.Header.Set("Authorization", "Bearer demo-admin")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	var out comparisonReport
	if w.Code == 200 {
		if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
			t.Fatal(e)
		}
	}
	return out, w.Code
}
func TestShadowHistoryRejectsBadInput(t *testing.T) {
	s := New(budgets.New(nil, 1000))
	encode := base64.RawURLEncoding.EncodeToString
	for _, q := range []url.Values{
		{"before": {"%"}}, {"before": {encode([]byte("yesterday id"))}}, {"before": {encode([]byte("2026-01-01T00:00:00Z"))}},
		{"before": {encode([]byte("2026-01-01T00:00:00Z a\x00"))}}, {"run": {"\x00"}}, {"direction": {"\xff"}},
	} {
		if _, code := shadowReport(t, s, q); code != 400 {
			t.Fatal(q, code)
		}
	}
	// The in-memory book has no records older than its single page.
	if r, code := shadowReport(t, s, url.Values{"before": {encode([]byte("2026-01-01T00:00:00Z a"))}}); code != 200 || len(r.Data) != 0 || r.Next != "" {
		t.Fatal(r, code)
	}
}
func TestShadowHistoryOutlivesWindow(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	wipe := func() {
		if _, e := db.Exec(ctx, "delete from usage_events where ledger='shadow'"); e != nil {
			t.Fatal(e)
		}
		if _, e := db.Exec(ctx, "delete from accounts where name='shadow'"); e != nil {
			t.Fatal(e)
		}
	}
	wipe()
	defer wipe()
	b := budgets.New(db, 10000)
	const total = 1003
	oldRun, newRun := strings.Repeat("a", 32), strings.Repeat("b", 32)
	start := time.Now().UTC().Add(-time.Hour)
	// Seed a full window directly. Only the last record needs the slower ledger path.
	account := budgets.Account{Limit: 10000, Pending: map[string]int64{}}
	seed := &pgx.Batch{}
	for i := range total {
		id := fmt.Sprintf("r%04d", i)
		p := &evaluation.Pair{ID: id, Run: newRun, Primary: evaluation.Measurement{Model: "mock-pro"}, Shadow: evaluation.Measurement{Model: "mock-fast", Status: "ok"}}
		if i < 3 {
			p.Run = oldRun
			p.Primary.Model, p.Shadow.Model = p.Shadow.Model, p.Primary.Model
		}
		// Groups of four share a timestamp, so page edges depend on the ID.
		ev := Event{ID: id, At: start.Add(time.Duration(i/4) * time.Second), Comparison: p}
		if i == 3 {
			ev.Comparison = nil
		}
		if i < total-1 {
			data, _ := json.Marshal(ev)
			seed.Queue("insert into usage_events values ('shadow',$1,$2,0,$3)", id, ev.At, data)
			if i >= total-501 {
				account.Events = append(account.Events, data)
			}
			continue
		}
		seed.Queue("insert into accounts values ('shadow',$1)", account)
		if e := db.SendBatch(ctx, seed).Close(); e != nil {
			t.Fatal(e)
		}
		if e := b.Reserve("shadow", id, 1); e != nil {
			t.Fatal(e)
		}
		if e := b.Settle("shadow", id, 0, ev); e != nil {
			t.Fatal(e)
		}
	}
	if a, e := b.Get("shadow"); e != nil || len(a.Events) != 500 || strings.Contains(string(a.Events[0]), "r0502") {
		t.Fatal(len(a.Events), e)
	}
	s := New(b)
	seen, legacy, before := []string{}, 0, ""
	for page, want := range []int{500, 499, 3} {
		r, code := shadowReport(t, s, url.Values{"before": {before}})
		if code != 200 || len(r.Data) != want || r.Summary.Pairs != want || (r.Next == "") != (page == 2) {
			t.Fatal(page, code, len(r.Data), r.Next)
		}
		for _, p := range r.Data {
			seen = append(seen, p.ID)
		}
		legacy += r.Legacy
		before = r.Next
	}
	if legacy != 1 || len(seen) != total-1 || seen[0] != "r1002" || seen[len(seen)-1] != "r0000" {
		t.Fatal(legacy, len(seen))
	}
	for i := 1; i < len(seen); i++ {
		if seen[i] >= seen[i-1] {
			t.Fatal("pages overlap or lose order", seen[i-1], seen[i])
		}
	}
	// Filters search the whole archive. Choices still describe the newest page.
	for _, q := range []url.Values{{"run": {oldRun}}, {"direction": {"mock-fast → mock-pro"}}} {
		r, _ := shadowReport(t, s, q)
		if len(r.Data) != 3 || r.Next != "" || len(r.Runs) != 1 || r.Runs[0] != newRun {
			t.Fatal(q, len(r.Data), r.Runs)
		}
	}
	first, _ := shadowReport(t, s, url.Values{"run": {newRun}})
	second, _ := shadowReport(t, s, url.Values{"run": {newRun}, "before": {first.Next}})
	if len(first.Data) != 500 || len(second.Data) != 499 || second.Next != "" {
		t.Fatal(len(first.Data), len(second.Data))
	}
}
