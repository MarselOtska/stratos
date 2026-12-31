package gateway

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"stratos/internal/budgets"
	"stratos/internal/evaluation"
	"strings"
	"unicode/utf8"
)

var runID = regexp.MustCompile("^[a-f0-9]{32}$")

func (e Event) measurement() evaluation.Measurement {
	return evaluation.Measurement{Provider: e.Provider, Model: e.Model, MS: e.MS, Input: e.Usage.Input, Output: e.Usage.Output, Cost: e.Cost, Confirmed: e.Confirmed, Status: e.Status, Object: e.Valid && e.Format == "json_object"}
}

type comparisonReport struct {
	Runs       []string
	Directions []string
	Legacy     int
	Summary    evaluation.Summary
	Data       []evaluation.Pair
	// Next is the cursor for older records. It is empty on the last page.
	Next string
}

func comparisons(rows []Event, run, direction string) comparisonReport {
	result := comparisonReport{Runs: []string{}, Directions: []string{}, Data: []evaluation.Pair{}}
	seen := map[string]bool{}
	runs := map[string]bool{}
	models := map[string]bool{}
	for _, r := range rows {
		if seen[r.ID] {
			continue
		}
		seen[r.ID] = true
		p := r.Comparison
		if p == nil {
			result.Legacy++
			continue
		}
		if !runs[p.Run] {
			result.Runs = append(result.Runs, p.Run)
			runs[p.Run] = true
		}
		route := p.Primary.Model + " → " + p.Shadow.Model
		if !models[route] {
			result.Directions = append(result.Directions, route)
			models[route] = true
		}
		if (run == "" || p.Run == run) && (direction == "" || route == direction) {
			result.Data = append(result.Data, *p)
		}
	}
	result.Summary = evaluation.Summarize(result.Data)
	return result
}

// shadowPage loads one page of retained shadow events, newest first.
func (s *Server) shadowPage(r *http.Request, run, direction string) ([]Event, string, error) {
	rows, next, e := s.Book.ShadowHistory(r.Context(), run, direction, r.URL.Query().Get("before"))
	out := make([]Event, len(rows))
	for i, row := range rows {
		json.Unmarshal(row, &out[i])
	}
	return out, next, e
}
func (s *Server) comparisonReport(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	run, direction := q.Get("run"), q.Get("direction")
	// PostgreSQL text cannot hold these.
	if strings.ContainsRune(run+direction, 0) || !utf8.ValidString(run) || !utf8.ValidString(direction) {
		fail(w, 400, "invalid comparison filter")
		return
	}
	rows, next, e := s.shadowPage(r, run, direction)
	result := comparisons(rows, run, direction)
	if e == nil && (run != "" || direction != "") {
		// Filter choices describe the unfiltered page at the same position.
		rows, _, e = s.shadowPage(r, "", "")
		all := comparisons(rows, "", "")
		result.Runs, result.Directions, result.Legacy = all.Runs, all.Directions, all.Legacy
	}
	if errors.Is(e, budgets.BadCursor) {
		fail(w, 400, "invalid history cursor")
		return
	}
	if e != nil {
		fail(w, 503, "shadow ledger unavailable")
		return
	}
	result.Next = next
	send(w, 200, result)
}
