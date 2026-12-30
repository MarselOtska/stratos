package gateway

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http/httptest"
	"os"
	"stratos/internal/budgets"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLab(t *testing.T) {
	for i := 1; i <= 8; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			v := Lab(i)
			t.Log(v.Detail)
			if !v.Pass {
				t.Fatal(v)
			}
		})
	}
}
func TestLedger(t *testing.T) {
	var db *pgxpool.Pool
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		var e error
		db, e = pgxpool.New(context.Background(), url)
		if e != nil {
			t.Fatal(e)
		}
		defer db.Close()
	}
	b := budgets.New(db, 100)
	k := time.Now().String()
	writers := []*budgets.Book{b}
	if db != nil {
		writers = append(writers, budgets.New(db, 100))
	}
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b := writers[i%len(writers)]
			id := fmt.Sprint(i)
			if b.Reserve(k, id, 10) == nil {
				b.Settle(k, id, 10, id)
				b.Settle(k, id, 10, id)
			}
		}()
	}
	wg.Wait()
	a, e := b.Get(k)
	if e != nil || a.Spent != 100 || a.Held != 0 || len(a.Events) != 10 {
		t.Fatal(a, e)
	}
}
func FuzzRequest(f *testing.F) {
	f.Add("{}")
	f.Fuzz(func(t *testing.T, x string) {
		r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(x))
		r.Header.Set("Authorization", "Bearer demo")
		New(budgets.New(nil, 0)).ServeHTTP(httptest.NewRecorder(), r)
	})
}
func TestCancellation(t *testing.T) {
	s := New(budgets.New(nil, 100000))
	s.Targets[0].Adapter.Delay = time.Hour
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"mock-pro","messages":[{"role":"user","content":"ping"}]}`)).WithContext(ctx)
	r.Header.Set("Authorization", "Bearer demo")
	done := make(chan struct{})
	go func() { s.ServeHTTP(httptest.NewRecorder(), r); close(done) }()
	deadline := time.After(time.Second)
	for {
		a, _ := s.Book.Get("primary")
		if a.Held > 0 {
			break
		}
		select {
		case <-deadline:
			t.Fatal("no reservation")
		case <-time.After(time.Millisecond):
		}
	}
	cancel()
	<-done
	a, _ := s.Book.Get("primary")
	if a.Held != 0 || len(s.Targets[0].Slots) != 0 {
		t.Fatal(a)
	}
}
func TestShadowCannotUseTools(t *testing.T) {
	s := New(budgets.New(nil, 100000))
	s.Targets[0].Model.Tools = true
	r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"mock-pro","messages":[{"role":"user","content":"ping"}],"tools":[{"type":"function"}]}`))
	r.Header.Set("Authorization", "Bearer demo")
	r.Header.Set("X-Shadow", "true")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	s.Wait()
	a, _ := s.Book.Get("shadow")
	if w.Code != 200 || len(a.Events) > 0 {
		t.Fatal(w.Code, a)
	}
}

func TestDispatchUsesEligibleTargetWithDuplicateModelID(t *testing.T) {
	s := New(budgets.New(nil, 100000))
	s.Targets[0].Model.Local = false
	s.Targets[1].Model.ID = s.Targets[0].Model.ID
	s.Policy.Allow = []string{"Cirrus"}
	r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"mock-pro","messages":[{"role":"user","content":"private"}]}`))
	r.Header.Set("Authorization", "Bearer demo")
	r.Header.Set("X-Local-Only", "true")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 200 || s.Targets[0].Snapshot().Calls != 0 || s.Targets[1].Snapshot().Calls != 1 {
		t.Fatalf("status %d, models %+v", w.Code, s.Models())
	}
	a, _ := s.Book.Get("primary")
	ev := events(a)[0]
	if ev.Provider != "Cirrus" || ev.Decision == nil || !ev.Decision.LocalOnly {
		t.Fatal(ev)
	}
	c := ev.Decision.Candidates
	if c[0].Excluded != "Local only" || c[0].Score != nil || c[1].Outcome != "Completed" || c[1].Rank != 1 {
		t.Fatal(c)
	}
}

func TestRecordedFallback(t *testing.T) {
	for _, test := range []struct {
		scenario int
		outcome  string
	}{{1, "Retryable failure"}, {2, "Deadline exceeded"}, {5, "Stream interrupted"}} {
		result := Lab(test.scenario)
		if !result.Pass || len(result.Events) == 0 || result.Events[0].Decision == nil {
			t.Fatal(result)
		}
		latest := result.Events[0].Decision
		if latest.Candidates[0].Outcome != test.outcome {
			t.Fatal(latest)
		}
		if test.scenario == 5 {
			if latest.Candidates[1].Outcome != "" {
				t.Fatal("stream replayed")
			}
			continue
		}
		if latest.Candidates[1].Outcome != "Completed" || result.Events[1].Decision.Candidates[1].Outcome != "" {
			t.Fatal("incorrect fallback chronology")
		}
	}
}
