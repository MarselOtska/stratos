package gateway

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"stratos/internal/budgets"
	"stratos/internal/providers"
)

func TestTelemetry(t *testing.T) {
	spans := tracetest.NewSpanRecorder()
	tp := trace.NewTracerProvider(trace.WithSpanProcessor(spans))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	defer otel.SetTracerProvider(previous)

	s := New(budgets.New(nil, 1000000))
	s.Policy.Strategy = "priority"
	s.Targets[0].Threshold = 100 // Keep Atlas eligible as the failing shadow.
	s.Targets[0].Adapter = providers.Adapter{Fault: "offline"}
	call := func(key, body, shadow string) *httptest.ResponseRecorder {
		r := httptest.NewRequestWithContext(context.Background(), "POST", "/v1/chat/completions", strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+key)
		r.Header.Set("X-Shadow", shadow)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w
	}
	const private = "private-sentinel"
	body := `{"model":"stratos-auto","messages":[{"role":"user","content":"` + private + `"}],"stream":true}`
	if w := call("demo", body, "false"); w.Code != 200 || !w.Flushed || !strings.Contains(w.Body.String(), "[DONE]") {
		t.Fatal(w.Code, w.Flushed, w.Body)
	}
	call("wrong", body, "false")
	call("demo", "{", "false")
	for range cap(s.workers) {
		s.workers <- struct{}{}
	}
	call("demo", body, "true")
	for range cap(s.workers) {
		<-s.workers
	}
	call("demo", body, "true")
	s.Wait()

	r := httptest.NewRequest("GET", "/metrics", nil)
	r.Header.Set("Authorization", "Bearer "+s.Admin)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	out := w.Body.String()
	for _, want := range []string{
		`stratos_requests_total{code="200"} 3`,
		`stratos_requests_total{code="400"} 1`,
		`stratos_requests_total{code="401"} 1`,
		"stratos_requests_active 0",
		"stratos_request_duration_seconds_count 5",
		`stratos_request_duration_seconds_bucket{le="+Inf"} 5`,
		`stratos_fallbacks_total{ledger="primary"} 3`,
		"stratos_shadow_dropped_total 1",
		"stratos_evaluations_total{result=",
		`stratos_ttft_seconds_count{ledger="primary",provider="Cirrus",model="mock-fast"} 3`,
		`stratos_errors_total{provider="Atlas",model="mock-pro"}`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s", want)
		}
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		series := line
		if !strings.HasPrefix(line, "#") {
			series = line[:strings.LastIndex(line, " ")]
		}
		if seen[series] {
			t.Errorf("duplicate %s", series)
		}
		seen[series] = true
	}
	names := map[string]bool{}
	for _, span := range spans.Ended() {
		names[span.Name()] = true
		for _, a := range span.Attributes() {
			if strings.Contains(a.Value.String(), private) {
				t.Error("prompt in span")
			}
		}
		if strings.Contains(span.Status().Description, private) {
			t.Error("prompt in span status")
		}
	}
	for _, name := range []string{"gateway", "authenticate", "route", "budget.reserve", "provider.Atlas", "retry.wait", "provider.Cirrus", "budget.settle", "shadow"} {
		if !names[name] {
			t.Errorf("missing span %s", name)
		}
	}
	if strings.Contains(out, private) {
		t.Error("prompt in metrics")
	}
}

func TestHistogramBucketsAreCumulative(t *testing.T) {
	var m metrics
	m.observe("x", "", .02)
	m.observe("x", "", (30 * time.Second).Seconds())
	var b strings.Builder
	m.write(&b)
	for _, want := range []string{`x_bucket{le="0.01"} 0`, `x_bucket{le="0.025"} 1`, `x_bucket{le="10"} 1`, `x_bucket{le="+Inf"} 2`, "x_sum 30.02", "x_count 2"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %s in %s", want, b.String())
		}
	}
}
