package gateway

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

// Upper bounds in seconds. They cover the 9 ms mock through the two-attempt request deadline.
var bounds = [...]float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10}

type histogram struct {
	buckets [len(bounds)]int64
	count   int64
	sum     float64
}

// metrics keeps process-local series keyed by their full name. Labels hold only
// configured identities and fixed outcomes, so request input cannot add series.
type metrics struct {
	mu         sync.Mutex
	counters   map[string]int64
	histograms map[string]*histogram
	active     int64
}

func (m *metrics) add(series string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.counters == nil {
		m.counters = map[string]int64{}
	}
	m.counters[series]++
}

func (m *metrics) observe(name, labels string, seconds float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.histograms == nil {
		m.histograms = map[string]*histogram{}
	}
	key := name + "|" + labels
	h := m.histograms[key]
	if h == nil {
		h = &histogram{}
		m.histograms[key] = h
	}
	h.count++
	h.sum += seconds
	for i, bound := range bounds {
		if seconds <= bound {
			h.buckets[i]++
		}
	}
}

// begin tracks one inference request and returns its completion callback.
func (m *metrics) begin() func(status int) {
	start := time.Now()
	m.mu.Lock()
	m.active++
	m.mu.Unlock()
	return func(status int) {
		m.mu.Lock()
		m.active--
		m.mu.Unlock()
		m.add(fmt.Sprintf("stratos_requests_total{code=\"%d\"}", status))
		m.observe("stratos_request_duration_seconds", "", time.Since(start).Seconds())
	}
}

func (m *metrics) write(w io.Writer) {
	m.mu.Lock()
	defer m.mu.Unlock()
	fmt.Fprintf(w, "# TYPE stratos_requests_active gauge\nstratos_requests_active %d\n", m.active)
	last := ""
	for _, series := range slices.Sorted(maps.Keys(m.counters)) {
		if name, _, _ := strings.Cut(series, "{"); name != last {
			fmt.Fprintf(w, "# TYPE %s counter\n", name)
			last = name
		}
		fmt.Fprintf(w, "%s %d\n", series, m.counters[series])
	}
	last = ""
	for _, key := range slices.Sorted(maps.Keys(m.histograms)) {
		h := m.histograms[key]
		name, labels, _ := strings.Cut(key, "|")
		if name != last {
			fmt.Fprintf(w, "# TYPE %s histogram\n", name)
			last = name
		}
		prefix, suffix := "", ""
		if labels != "" {
			prefix, suffix = labels+",", "{"+labels+"}"
		}
		for i, bound := range bounds {
			fmt.Fprintf(w, "%s_bucket{%sle=\"%g\"} %d\n", name, prefix, bound, h.buckets[i])
		}
		fmt.Fprintf(w, "%s_bucket{%sle=\"+Inf\"} %d\n%s_sum%s %g\n%s_count%s %d\n", name, prefix, h.count, name, suffix, h.sum, name, suffix, h.count)
	}
}

func (s *Server) metrics(w http.ResponseWriter, spent int64) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	for _, g := range []struct {
		name  string
		value any
	}{
		{"stratos_spend_microdollars", spent},
		{"stratos_shadow_active", len(s.workers)},
		{"stratos_goroutines", runtime.NumGoroutine()},
		{"stratos_heap_bytes", mem.HeapAlloc},
	} {
		fmt.Fprintf(w, "# TYPE %s gauge\n%s %v\n", g.name, g.name, g.value)
	}
	models := s.Models()
	for _, family := range []struct{ name, kind string }{{"stratos_attempts_total", "counter"}, {"stratos_errors_total", "counter"}, {"stratos_latency_ewma_ms", "gauge"}, {"stratos_circuit", "gauge"}} {
		fmt.Fprintf(w, "# TYPE %s %s\n", family.name, family.kind)
		for _, m := range models {
			labels := fmt.Sprintf("provider=%q,model=%q", m.Provider, m.ID)
			var value any = 1
			switch family.name {
			case "stratos_attempts_total":
				value = m.Calls
			case "stratos_errors_total":
				value = m.Errors
			case "stratos_latency_ewma_ms":
				value = m.Latency
			default:
				labels += fmt.Sprintf(",state=%q", m.State)
			}
			fmt.Fprintf(w, "%s{%s} %v\n", family.name, labels, value)
		}
	}
	s.stats.write(w)
}

// statusWriter remembers the response code. Unwrap keeps stream flushing available.
type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.code == 0 {
		w.code = code
	}
	w.ResponseWriter.WriteHeader(code)
}
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *statusWriter) status() int {
	if w.code == 0 {
		return http.StatusOK
	}
	return w.code
}
