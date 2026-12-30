package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"stratos/internal/evaluation"
	"stratos/internal/providers"
	"time"
)

func main() {
	b, e := os.ReadFile("scenarios/v1.json")
	if e != nil {
		log.Fatal(e)
	}
	var cases []evaluation.Case
	if json.Unmarshal(b, &cases) != nil || len(cases) < 50 {
		log.Fatal("invalid dataset")
	}
	pass := 0
	var cost int
	model := "mock-pro"
	for _, c := range cases {
		v, e := (providers.Adapter{}).Run(context.Background(), providers.Request{Model: model, Max: 128, Messages: []providers.Message{{Role: "user", Content: c.Prompt}}}, func(string) error { return nil })
		if e == nil && (evaluation.Deterministic{}).Pass(c, v.Text) {
			pass++
		}
		cost += v.Usage.Input*2 + v.Usage.Output*6
	}
	lo, hi := evaluation.Interval(pass, len(cases))
	json.NewEncoder(os.Stdout).Encode(map[string]any{"dataset": "v1", "model": model + "-v1", "policy": "direct", "sample": 1, "evaluator": "rules-v1", "at": time.Now().UTC(), "passed": pass, "n": len(cases), "wilson95": []float64{lo, hi}, "demo_micro_usd": cost})
}
