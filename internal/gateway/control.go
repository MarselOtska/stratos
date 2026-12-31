package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"stratos/internal/budgets"
	"stratos/internal/routing"
	"strconv"
	"strings"
	"sync"
	"time"
)

func events(a budgets.Account) []Event {
	out := []Event{}
	for _, b := range a.Events {
		var e Event
		json.Unmarshal(b, &e)
		out = append(out, e)
	}
	slices.Reverse(out)
	return out
}
func (s *Server) control(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/")
	parts := strings.Split(path, "/")
	id := ""
	if len(parts) == 2 {
		id = parts[1]
	}
	if r.Method == "PUT" && path == "policy" {
		var p routing.Policy
		if !decode(r, &p) || !p.Valid() {
			fail(w, 400, "invalid policy or weights")
			return
		}
		s.mu.Lock()
		s.Policy = p
		s.mu.Unlock()
		send(w, 200, p)
		return
	}
	if r.Method == "PUT" && parts[0] == "budgets" && (id == "primary" || id == "shadow") {
		var v struct{ Limit int64 }
		if !decode(r, &v) || v.Limit < 0 || s.Book.Limit(id, v.Limit) != nil {
			fail(w, 409, "limit below committed spend or invalid")
			return
		}
		send(w, 200, v)
		return
	}
	if r.Method == "POST" && parts[0] == "lab" {
		i, _ := strconv.Atoi(id)
		if i >= 1 && i <= 8 {
			send(w, 200, Lab(i))
			return
		}
	}
	if path == "evaluations" && r.Method == "POST" {
		r.URL.Path = "/v1/chat/completions"
		r.Header.Set("X-Shadow", "true")
		r.Header.Set("X-Local-Only", "true")
		s.ServeHTTP(w, r)
		return
	}
	if r.Method != "GET" {
		fail(w, 405, "unsupported operation")
		return
	}
	s.mu.Lock()
	p := s.Policy
	s.mu.Unlock()
	switch path {
	case "evaluations/comparisons":
		s.comparisonReport(w, r)
		return
	case "policy":
		send(w, 200, p)
		return
	case "models", "providers":
		send(w, 200, s.Models())
		return
	}
	a, e := s.Book.Get("primary")
	b, f := s.Book.Get("shadow")
	if e != nil || f != nil {
		fail(w, 503, "storage unavailable")
		return
	}
	if path == "usage" || path == "costs" {
		q := r.URL.Query()
		group := q.Get("group")
		if group == "" {
			group = "day"
		}
		start := time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
		end := time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)
		var err error
		if q.Has("from") {
			start, err = time.Parse(time.DateOnly, q.Get("from"))
		}
		if err == nil && q.Has("until") {
			end, err = time.Parse(time.DateOnly, q.Get("until"))
		}
		if err != nil || !end.After(start) || (group != "day" && group != "month") {
			fail(w, 400, "expected group day or month and ascending UTC dates from, until (exclusive)")
			return
		}
		report, err := s.Book.Report(r.Context(), start, end, group == "month")
		if err != nil {
			fail(w, 503, "usage report unavailable")
			return
		}
		a.Events = nil
		b.Events = nil
		send(w, 200, map[string]any{"primary": a, "shadow": b, "data": report, "group": group, "unit": "micro_usd"})
		return
	}
	rows := events(a)
	sh := events(b)
	a.Events = nil
	b.Events = nil
	switch parts[0] {
	case "budgets":
		send(w, 200, map[string]any{"primary": a, "shadow": b})
		return
	case "overview":
		send(w, 200, map[string]any{"requests": rows, "shadow": sh, "providers": s.Models(), "policy": p, "primary": a, "secondary": b})
		return
	case "evaluations":
		rows = sh
	case "requests", "routing-decisions":
	case "":
		if path == "/metrics" {
			fmt.Fprintf(w, "stratos_spend_microdollars %d\nstratos_shadow_active %d\n", a.Spent, len(s.workers))
			for _, m := range s.Models() {
				fmt.Fprintf(w, "stratos_attempts_total{provider=%q} %d\nstratos_errors_total{provider=%q} %d\nstratos_latency_ewma_ms{provider=%q} %f\nstratos_circuit{provider=%q,state=%q} 1\n", m.Provider, m.Calls, m.Provider, m.Errors, m.Provider, m.Latency, m.Provider, m.State)
			}
			return
		}
		fallthrough
	default:
		fail(w, 404, "unknown endpoint")
		return
	}
	if id != "" {
		for _, v := range rows {
			if v.ID == id {
				send(w, 200, v)
				return
			}
		}
		fail(w, 404, "unknown id")
		return
	}
	if c := r.URL.Query().Get("cursor"); c != "" {
		i := slices.IndexFunc(rows, func(v Event) bool { return v.ID+"-"+strconv.Itoa(v.Attempt) == c })
		if i < 0 {
			fail(w, 400, "expired cursor")
			return
		}
		rows = rows[i+1:]
	}
	next := ""
	if len(rows) > 50 {
		rows = rows[:50]
		next = rows[49].ID + "-" + strconv.Itoa(rows[49].Attempt)
	}
	send(w, 200, map[string]any{"data": rows, "next": next})
}

type Report struct {
	Comparison *comparisonReport `json:",omitempty"`
	Pass       bool
	Detail     string
	Events     []Event
}

func Lab(i int) Report {
	s := New(budgets.New(nil, 1000000))
	s.Policy.Strategy = "priority"
	t := s.Targets[0]
	t.Adapter.Delay = time.Millisecond
	s.Targets[1].Adapter.Delay = time.Millisecond
	call := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(fmt.Sprintf(`{"model":"stratos-auto","messages":[{"role":"user","content":"test"}],"max_tokens":10,"stream":%t,"response_format":{"type":"json_object"}}`, i == 5)))
		if i == 5 {
			r.Body = httptest.NewRequest("POST", "/", strings.NewReader(`{"model":"stratos-auto","stream":true,"messages":[{"role":"user","content":"test"}]}`)).Body
		}
		r.Header.Set("Authorization", "Bearer demo")
		if i == 4 {
			r.Header.Set("X-Local-Only", "true")
		}
		if i == 6 {
			r.Header.Set("X-Shadow", "true")
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w
	}
	switch i {
	case 1:
		t.Adapter.Fault = "offline"
	case 2:
		s.Timeout = 15 * time.Millisecond
		t.Adapter.Delay = time.Second
	case 3:
		s.Book.Limit("primary", 0)
	case 4:
		t.Model.Local = false
	case 5:
		t.Adapter.Fault = "interrupt"
	case 6:
		s.Targets[1].Adapter.Fault = "json"
	case 7:
		var wg sync.WaitGroup
		s.Book.Limit("primary", 1000)
		for j := 0; j < 100; j++ {
			wg.Add(1)
			go func() { defer wg.Done(); call() }()
		}
		wg.Wait()
		a, _ := s.Book.Get("primary")
		return Report{nil, a.Spent > 0 && a.Spent <= 1000 && a.Held == 0 && len(a.Events) < 100, fmt.Sprintf("100 contenders · %d admitted · %d / 1000 µUSD · %d held", len(a.Events), a.Spent, a.Held), events(a)}
	case 8:
		t.Threshold = 1
		t.Cooldown = time.Hour
		t.Adapter.Fault = "offline"
		call()
		open := t.Snapshot().State
		t.Until = time.Now().Add(-time.Second)
		half := t.Snapshot().State
		t.Adapter.Fault = ""
		call()
		closed := t.Snapshot().State
		return Report{nil, open == "OPEN" && half == "HALF_OPEN" && closed == "CLOSED", open + " → " + half + " → " + closed, nil}
	}
	w := call()
	s.Wait()
	a, _ := s.Book.Get("primary")
	rows := events(a)
	pass := false
	detail := fmt.Sprintf("HTTP %d · %d attempts · %s", w.Code, len(rows), w.Header().Get("X-Stratos-Route"))
	switch i {
	case 1, 2:
		pass = len(rows) == 2 && rows[0].Model == "mock-fast" && rows[1].Status == "failed" && w.Code == 200 && (i == 1 || rows[1].MS >= 14)
	case 3:
		pass = w.Code == 402 && t.Snapshot().Calls == 0 && len(rows) == 0
	case 4:
		pass = w.Code == 200 && t.Snapshot().Calls == 0
	case 5:
		pass = strings.Count(w.Body.String(), "STRATOS") == 1 && strings.Contains(w.Body.String(), "interrupted") && len(rows) == 1
	case 6:
		b, _ := s.Book.Get("shadow")
		sh := events(b)
		pass = len(sh) == 1 && !sh[0].Valid && len(rows) == 1 && rows[0].Valid
		detail = "Primary JSON valid · shadow JSON invalid"
		rows = append(rows, sh...)
		report := comparisons(sh, "", "")
		return Report{Comparison: &report, Pass: pass && report.Summary.Regressions == 1, Detail: detail, Events: rows}
	}
	return Report{nil, pass, detail, rows}
}
