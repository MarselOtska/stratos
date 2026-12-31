package gateway

import (
	"net/http"
	"regexp"
	"stratos/internal/evaluation"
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
func (s *Server) comparisonReport(w http.ResponseWriter, r *http.Request) {
	a, e := s.Book.Get("shadow")
	if e != nil {
		fail(w, 503, "shadow ledger unavailable")
		return
	}
	q := r.URL.Query()
	send(w, 200, comparisons(events(a), q.Get("run"), q.Get("direction")))
}
