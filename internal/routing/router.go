package routing

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sort"
)

type Model struct {
	ID, Provider, State           string
	Local, Tools, JSON            bool
	Context, Weight               int
	Input, Output                 int64
	Latency, Quality, Reliability float64
	Calls, Errors                 int
	Score                         float64
	Estimate                      int64
}
type Policy struct {
	Strategy    string
	Local       bool
	Allow       []string
	MaxMS       float64
	Weights     [4]float64
	Tools, JSON bool
	Sample      float64
}
type Request struct {
	Model              string
	Local, Tools, JSON bool
	Input, Output      int
	Remaining          int64
}
type Router interface {
	Rank([]Model, Request) []Model
}
type ModelRegistry interface{ Models() []Model }

var Strategies = []string{"balanced", "cost", "latency", "quality", "weighted", "priority", "local", "capability"}

func (p Policy) Valid() bool {
	var sum float64
	for _, w := range p.Weights {
		if w < 0 || w > 1 {
			return false
		}
		sum += w
	}
	return math.Abs(sum-1) < 0.00001 && slices.Contains(Strategies, p.Strategy) && p.Sample >= 0 && p.Sample <= 1 && p.MaxMS >= 0
}
func (p Policy) Rank(ms []Model, r Request) []Model {
	out := []Model{}
	for _, m := range ms {
		m.Estimate = int64(r.Input)*m.Input + int64(r.Output)*m.Output
		if (r.Model != "stratos-auto" && r.Model != m.ID) || m.State == "OPEN" || (p.Local || r.Local || p.Strategy == "local") && !m.Local || (p.Tools || r.Tools) && !m.Tools || (p.JSON || r.JSON) && !m.JSON || len(p.Allow) > 0 && !slices.Contains(p.Allow, m.Provider) || r.Input+r.Output > m.Context || p.MaxMS > 0 && (m.Latency == 0 || m.Latency > p.MaxMS) || m.Estimate > r.Remaining {
			continue
		}
		l := 0.
		if m.Latency > 0 {
			l = 500 / (500 + m.Latency)
		}
		c := 10000 / (10000 + float64(m.Estimate))
		w := p.Weights
		m.Score = w[0]*m.Quality + w[1]*l + w[2]*c + w[3]*m.Reliability
		switch p.Strategy {
		case "cost":
			m.Score = c
		case "quality":
			m.Score = m.Quality
		case "latency":
			m.Score = l
		case "weighted":
			m.Score = math.Pow(rand.Float64(), 1/float64(m.Weight))
		case "priority", "capability":
			m.Score = 0
		}
		out = append(out, m)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}
func (p Policy) Explain(m Model) string {
	return fmt.Sprintf("%s · %s · score %.3f · privacy, capabilities, context and budget satisfied · %s · reserved %d µUSD", m.ID, p.Strategy, m.Score, m.State, m.Estimate)
}
