package gateway

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"io"
	"log/slog"
	randv "math/rand/v2"
	"net/http"
	"stratos/internal/budgets"
	"stratos/internal/evaluation"
	"stratos/internal/providers"
	"stratos/internal/resilience"
	"stratos/internal/routing"
	"strings"
	"sync"
	"time"
)

type Target struct {
	*resilience.Pool
	Adapter providers.Adapter
}
type Server struct {
	Book       *budgets.Book
	Targets    []*Target
	Admin, Key string
	Timeout    time.Duration
	mu         sync.Mutex
	Policy     routing.Policy
	workers    chan struct{}
	wg         sync.WaitGroup
	window     time.Time
	count      int
	RPM        int
	Lab        bool
	stats      metrics
}
type RateLimiter interface{ Allowed() bool }

func (s *Server) Allowed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.window) > time.Minute {
		s.window = time.Now()
		s.count = 0
	}
	s.count++
	return s.count <= s.RPM
}
func (s *Server) Wait() { s.wg.Wait() }
func New(b *budgets.Book) *Server {
	s := &Server{Book: b, Admin: "demo-admin", Key: "demo", Timeout: 2 * time.Second, workers: make(chan struct{}, 4), RPM: 6000, Policy: routing.Policy{Strategy: "balanced", Weights: [4]float64{.4, .25, .25, .1}, Sample: 1}}
	s.Add("mock-pro", "Atlas", true, 2, 6, .94, providers.Adapter{Delay: 24 * time.Millisecond})
	s.Add("mock-fast", "Cirrus", true, 1, 2, .75, providers.Adapter{Delay: 9 * time.Millisecond})
	return s
}
func (s *Server) Add(id, name string, local bool, in, out int64, q float64, a providers.Adapter) {
	s.Targets = append(s.Targets, &Target{&resilience.Pool{Model: routing.Model{ID: id, Provider: name, Local: local, Tools: a.URL != "" && name != "Anthropic", JSON: name != "Anthropic", Input: in, Output: out, Weight: 1, Quality: q, State: "CLOSED", Context: 16384}, Slots: make(chan struct{}, 32), Threshold: 3, Cooldown: 10 * time.Second}, a})
}
func (s *Server) Models() []routing.Model {
	var m []routing.Model
	for _, t := range s.Targets {
		m = append(m, t.Snapshot())
	}
	return m
}
func send(w http.ResponseWriter, n int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(n)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, n int, msg string) {
	send(w, n, map[string]any{"error": map[string]any{"message": msg, "code": n}})
}
func decode(r *http.Request, x any) bool {
	d := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 65536))
	d.DisallowUnknownFields()
	return d.Decode(x) == nil && d.Decode(new(any)) == io.EOF
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := rand.Text()
	w.Header().Set("X-Request-ID", id)
	path := r.URL.Path
	if path == "/health/live" {
		send(w, 200, true)
		return
	}
	if path == "/health/ready" {
		if _, e := s.Book.Get("primary"); e != nil {
			fail(w, 503, "storage unavailable")
			return
		}
		send(w, 200, true)
		return
	}
	ctx, span := otel.Tracer("stratos").Start(r.Context(), "gateway")
	defer span.End()
	r = r.WithContext(ctx)
	if path == "/v1/chat/completions" && r.Method == "POST" {
		rec := &statusWriter{ResponseWriter: w}
		w = rec
		done := s.stats.begin()
		defer func() { done(rec.status()) }()
	}
	_, auth := otel.Tracer("stratos").Start(ctx, "authenticate")
	admin := r.Header.Get("Authorization") == "Bearer "+s.Admin
	auth.End()
	if !admin && (!strings.HasPrefix(path, "/v1/") || r.Header.Get("Authorization") != "Bearer "+s.Key) {
		fail(w, 401, "bearer credential required")
		return
	}
	if path == "/v1/models" && r.Method == "GET" {
		list := []any{map[string]string{"id": "stratos-auto", "object": "model"}}
		for _, m := range s.Models() {
			list = append(list, map[string]string{"id": m.ID, "object": "model"})
		}
		send(w, 200, map[string]any{"object": "list", "data": list})
		return
	}
	if path != "/v1/chat/completions" || r.Method != "POST" {
		if admin {
			s.control(w, r)
		} else {
			fail(w, 404, "unknown endpoint")
		}
		return
	}
	if !s.Allowed() {
		fail(w, 429, "rate limit")
		return
	}
	var q providers.Request
	if !decode(r, &q) || len(q.Messages) == 0 || q.Model == "" || q.Max < 0 || q.Max > 8192 || q.Stream && len(q.Tools) > 0 || q.Format != nil && q.Format["type"] != "json_object" {
		fail(w, 400, "expected text messages, max_tokens <=8192, json_object or non-stream tools")
		return
	}
	for _, m := range q.Messages {
		if m.Content == "" || (m.Role != "user" && m.Role != "system" && m.Role != "assistant") {
			fail(w, 400, "invalid message")
			return
		}
	}
	if q.Max == 0 {
		q.Max = 256
	}
	q.Options = nil
	s.mu.Lock()
	p := s.Policy
	s.mu.Unlock()
	local := r.Header.Get("X-Local-Only")
	if local != "" && local != "true" && local != "false" {
		fail(w, 400, "invalid privacy flag")
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 2*s.Timeout+time.Second)
	defer cancel()
	run := id
	if admin && r.URL.Query().Has("run") {
		run = r.URL.Query().Get("run")
		if !runID.MatchString(run) {
			fail(w, 400, "run must be 32 lowercase hexadecimal characters")
			return
		}
	}
	event, ok := s.infer(ctx, w, q, p, id, "primary", local == "true", run, nil)
	if ok && r.Header.Get("X-Shadow") == "true" && len(q.Tools) == 0 && randv.Float64() < p.Sample {
		select {
		case s.workers <- struct{}{}:
			s.wg.Add(1)
			go func() {
				defer s.wg.Done()
				defer func() { <-s.workers }()
				c, stop := context.WithTimeout(context.Background(), s.Timeout)
				defer stop()
				q.Model = "stratos-auto"
				q.Stream = false
				for i := range q.Messages {
					q.Messages[i].Content = "[redacted]"
				}
				s.infer(c, nil, q, p, id, "shadow", true, run, &event)
			}()
		default:
			s.stats.add("stratos_shadow_dropped_total")
		}
	}
}

// spanEnd records a fixed description because upstream errors may quote content.
func spanEnd(span trace.Span, err error, description string) {
	if err != nil {
		span.SetStatus(codes.Error, description)
	}
	span.End()
}

type Event struct {
	Format                                                                   string            `json:",omitempty"`
	Comparison                                                               *evaluation.Pair  `json:",omitempty"`
	Decision                                                                 *routing.Decision `json:",omitempty"`
	ID, Model, Provider, Reason, Status, Trace, Project, Credential, Pricing string
	At                                                                       time.Time
	MS, TTFT                                                                 float64
	Usage                                                                    providers.Usage
	Confirmed, Valid                                                         bool
	Cost, Reserved                                                           int64
	Attempt                                                                  int
}

func (s *Server) infer(ctx context.Context, w http.ResponseWriter, q providers.Request, p routing.Policy, id, key string, local bool, run string, baseline *Event) (Event, bool) {
	ctx, span := otel.Tracer("stratos").Start(ctx, key)
	defer span.End()
	reject := func(n int, msg string) (Event, bool) {
		if w != nil {
			fail(w, n, msg)
		} else {
			s.stats.add("stratos_shadow_rejected_total")
		}
		return Event{}, false
	}
	a, e := s.Book.Get(key)
	if e != nil {
		return reject(503, "ledger unavailable")
	}
	raw, _ := json.Marshal(q)
	size := len(raw) + 128
	ms := s.Models()
	eligible := ms[:0]
	targets := make([]*Target, 0, len(ms))
	for idx, m := range ms {
		if (baseline == nil || m.ID != baseline.Model) && (key != "shadow" || m.Provider == "Atlas" || m.Provider == "Cirrus") {
			eligible = append(eligible, m)
			targets = append(targets, s.Targets[idx])
		}
	}
	req := routing.Request{Model: q.Model, Local: local, Tools: len(q.Tools) > 0, JSON: q.Format != nil, Input: size, Output: q.Max, Remaining: a.Limit - a.Spent - a.Held}
	_, routed := otel.Tracer("stratos").Start(ctx, "route")
	rank, decision := p.Decide(eligible, req)
	routed.End()
	if len(rank) == 0 {
		for _, c := range decision.Candidates {
			if c.Excluded == routing.BudgetExclusion {
				return reject(402, "raise budget or reduce max_tokens")
			}
		}
		return reject(503, "no eligible model, check capabilities, privacy or health")
	}
	started := false
	for i, m := range rank {
		if i >= 2 || ctx.Err() != nil {
			break
		}
		t := targets[m.TargetIndex]
		candidate := &decision.Candidates[m.TargetIndex]
		if !t.Start() {
			candidate.Outcome = "Unavailable at dispatch"
			continue
		}
		rid := fmt.Sprintf("%s-%d", id, i)
		_, held := otel.Tracer("stratos").Start(ctx, "budget.reserve")
		e = s.Book.Reserve(key, rid, m.Estimate)
		spanEnd(held, e, "reservation refused")
		if e != nil {
			t.Cancel()
			if errors.Is(e, budgets.Denied) {
				return reject(402, e.Error())
			}
			return reject(503, "reservation failed")
		}
		if i > 0 {
			s.stats.add(fmt.Sprintf("stratos_fallbacks_total{ledger=%q}", key))
		}
		q.Model = m.ID
		ev := Event{Decision: &decision, ID: id, At: time.Now().UTC(), Provider: m.Provider, Model: m.ID, Reason: p.Explain(m), Reserved: m.Estimate, Attempt: i + 1, Status: "ok", Project: "default", Credential: key, Pricing: "demo-v1", Trace: trace.SpanContextFromContext(ctx).TraceID().String()}
		if w != nil {
			w.Header().Set("X-Stratos-Route", m.ID)
		}
		chunk := func(delta any, finish any, u any) error {
			b, _ := json.Marshal(map[string]any{"id": id, "object": "chat.completion.chunk", "created": ev.At.Unix(), "model": m.ID, "choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}}, "usage": u})
			w.Header().Set("Content-Type", "text/event-stream")
			started = true
			_, e := fmt.Fprintf(w, "data: %s\n\n", b)
			if e == nil {
				e = http.NewResponseController(w).Flush()
			}
			return e
		}
		c, stop := context.WithTimeout(ctx, s.Timeout)
		c, sp := otel.Tracer("stratos").Start(c, "provider."+m.Provider)
		v, err := t.Adapter.Run(c, q, func(part string) error {
			if ev.TTFT == 0 {
				ev.TTFT = float64(time.Since(ev.At).Microseconds()) / 1000
			}
			if q.Stream {
				return chunk(map[string]string{"content": part}, nil, nil)
			}
			return nil
		})
		spanEnd(sp, err, "provider attempt failed")
		stop()
		ev.MS = float64(time.Since(ev.At).Microseconds()) / 1000
		labels := fmt.Sprintf("ledger=%q,provider=%q,model=%q", key, m.Provider, m.ID)
		s.stats.observe("stratos_attempt_duration_seconds", labels, ev.MS/1000)
		if q.Stream && ev.TTFT > 0 {
			s.stats.observe("stratos_ttft_seconds", labels, ev.TTFT/1000)
		}
		t.End(ev.MS, err != nil && ctx.Err() == nil)
		ev.Usage = v.Usage
		ev.Confirmed = v.Confirmed
		ev.Format = "text"
		if q.Format != nil {
			ev.Format = "json_object"
			ev.Valid = evaluation.Object(v.Text)
		}
		ev.Cost = m.Estimate
		if v.Confirmed && v.Usage.Input >= 0 && v.Usage.Input <= size && v.Usage.Output >= 0 && v.Usage.Output <= q.Max {
			ev.Cost = int64(v.Usage.Input)*m.Input + int64(v.Usage.Output)*m.Output
		} else {
			ev.Confirmed = false
			if t.Adapter.URL == "" {
				ev.Cost = int64(v.Usage.Output) * m.Output
			}
		}
		candidate.Outcome = "Completed"
		if err != nil {
			ev.Status = "failed"
			switch {
			case started:
				candidate.Outcome = "Stream interrupted"
			case ctx.Err() != nil:
				candidate.Outcome = "Request canceled"
			case errors.Is(err, context.DeadlineExceeded):
				candidate.Outcome = "Deadline exceeded"
			case v.Retry:
				candidate.Outcome = "Retryable failure"
			default:
				candidate.Outcome = "Provider failure"
			}
		}
		if baseline != nil {
			pair := evaluation.Compare(baseline.measurement(), ev.measurement(), ev.Format == "json_object")
			pair.ID = id
			pair.Run = run
			pair.At = ev.At
			pair.Strategy = p.Strategy
			pair.Sample = p.Sample
			ev.Comparison = &pair
			s.stats.add(fmt.Sprintf("stratos_evaluations_total{result=%q}", pair.Result))
		}
		_, settled := otel.Tracer("stratos").Start(ctx, "budget.settle")
		e = s.Book.Settle(key, rid, ev.Cost, ev)
		spanEnd(settled, e, "settlement pending")
		if e != nil {
			slog.Error("settlement pending", "id", id)
			err = e
			v.Retry = false
		}
		slog.Info("inference", "id", id, "model", m.ID, "ms", ev.MS, "status", ev.Status)
		if err != nil {
			if started {
				fmt.Fprint(w, "data: {\"error\":{\"message\":\"stream interrupted\"}}\n\n")
				return ev, false
			}
			if !v.Retry || len(q.Tools) > 0 || i+1 >= len(rank) {
				break
			}
			_, wait := otel.Tracer("stratos").Start(ctx, "retry.wait")
			select {
			case <-ctx.Done():
			case <-time.After(max(v.Wait, (20<<i)*time.Millisecond+time.Duration(randv.IntN(10))*time.Millisecond)):
			}
			wait.End()
			continue
		}
		if w != nil {
			usage := map[string]any{"prompt_tokens": ev.Usage.Input, "completion_tokens": ev.Usage.Output, "total_tokens": ev.Usage.Input + ev.Usage.Output, "confirmed": ev.Confirmed}
			if q.Stream {
				chunk(map[string]string{}, "stop", usage)
				fmt.Fprint(w, "data: [DONE]\n\n")
			} else {
				msg := map[string]any{"role": "assistant", "content": v.Text}
				finish := "stop"
				if len(v.Tools) > 0 && string(v.Tools) != "null" {
					msg["tool_calls"] = v.Tools
					finish = "tool_calls"
				}
				send(w, 200, map[string]any{"id": id, "object": "chat.completion", "created": ev.At.Unix(), "model": m.ID, "choices": []any{map[string]any{"index": 0, "message": msg, "finish_reason": finish}}, "usage": usage, "routing": ev.Reason})
			}
		}
		return ev, true
	}
	return reject(503, "eligible providers failed or busy")
}
