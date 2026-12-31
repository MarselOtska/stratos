package main

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/trace"
	"log"
	"net/http"
	"os"
	"os/signal"
	"stratos/internal/budgets"
	"stratos/internal/gateway"
	"stratos/internal/providers"
	"strconv"
	"syscall"
	"time"
)

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func num(k string, d int) int {
	n, e := strconv.Atoi(env(k, strconv.Itoa(d)))
	if e != nil || n <= 0 || n > 1000000000 {
		log.Fatal(k)
	}
	return n
}
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	var db *pgxpool.Pool
	var err error
	if url := os.Getenv("DATABASE_URL"); url != "" {
		db, err = pgxpool.New(ctx, url)
		if err != nil {
			log.Fatal("database config")
		}
		defer db.Close()
		for _, path := range []string{"migrations/001.sql", "migrations/002.sql", "migrations/003.sql"} {
			sql, e := os.ReadFile(path)
			if e != nil {
				log.Fatal(e)
			}
			if _, err = db.Exec(ctx, string(sql)); err != nil {
				log.Fatal(err)
			}
		}
	}
	opts := []trace.TracerProviderOption{}
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "" {
		exp, e := otlptracehttp.New(ctx)
		if e != nil {
			log.Fatal(e)
		}
		opts = append(opts, trace.WithBatcher(exp))
	}
	tp := trace.NewTracerProvider(opts...)
	otel.SetTracerProvider(tp)
	defer tp.Shutdown(context.Background())
	s := gateway.New(budgets.New(db, int64(num("LIMIT_MICRO_USD", 10000000))))
	s.Key = env("API_KEY", "demo")
	s.Admin = env("ADMIN_KEY", "demo-admin")
	if s.Key == s.Admin {
		log.Fatal("distinct keys required")
	}
	s.RPM = num("RPM", 6000)
	s.Timeout = time.Duration(num("TIMEOUT_MS", 5000)) * time.Millisecond
	if url := os.Getenv("OLLAMA_URL"); url != "" {
		s.Add(env("OLLAMA_MODEL", "llama3.2"), "Ollama", false, 0, 0, 0, providers.Adapter{URL: url + "/v1/chat/completions"})
	}
	for _, x := range [][]string{{"OpenAI", "OPENAI_API_KEY", "gpt-4o-mini", "https://api.openai.com/v1/chat/completions"}, {"Anthropic", "ANTHROPIC_API_KEY", "claude-sonnet-4-5", "https://api.anthropic.com/v1/chat/completions"}} {
		if k := os.Getenv(x[1]); k != "" {
			if s.Admin == "demo-admin" || s.Key == "demo" {
				log.Fatal("replace demo credentials before enabling cloud")
			}
			s.Add(x[2], x[0], false, 4, 16, 0, providers.Adapter{URL: x[3], Key: k})
		}
	}
	for _, t := range s.Targets {
		t.Slots = make(chan struct{}, num("POOL_SLOTS", 32))
		t.Threshold = num("BREAKER_THRESHOLD", 3)
		t.Cooldown = time.Duration(num("COOLDOWN_MS", 10000)) * time.Millisecond
	}
	srv := http.Server{Addr: env("ADDR", "127.0.0.1:8787"), Handler: s, ReadTimeout: 10 * time.Second, WriteTimeout: 2*s.Timeout + 15*time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		if e := srv.ListenAndServe(); e != http.ErrServerClosed {
			log.Fatal(e)
		}
	}()
	log.Print(srv.Addr)
	<-ctx.Done()
	stop, c := context.WithTimeout(context.Background(), 15*time.Second)
	defer c()
	srv.Shutdown(stop)
	s.Wait()
}
