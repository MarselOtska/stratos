package gateway

import (
	"encoding/json"
	"net/http/httptest"
	"stratos/internal/budgets"
	"stratos/internal/evaluation"
	"strings"
	"testing"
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
