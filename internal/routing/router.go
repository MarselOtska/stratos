package routing

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sort"
)

type Model struct {
	TargetIndex                   int `json:"-"`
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

// Candidate captures the admission result before optimization. A nil score
// means the model was excluded, distinct from a legitimate score of zero.
type Candidate struct {
	Model, Provider, State string
	Estimate               int64
	Score                  *float64 `json:",omitempty"`
	Rank                   int      `json:",omitempty"`
	Excluded               string   `json:",omitempty"`
	Outcome                string   `json:",omitempty"`
}

const BudgetExclusion = "Insufficient budget"

type Decision struct {
	Strategy, Requested string
	LocalOnly           bool
	Candidates          []Candidate
}

func (p Policy) exclusion(m Model, r Request) string {
	switch {
	case r.Model != "stratos-auto" && r.Model != m.ID:
		return "Different model requested"
	case (p.Local || r.Local || p.Strategy == "local") && !m.Local:
		return "Local only"
	case len(p.Allow) > 0 && !slices.Contains(p.Allow, m.Provider):
		return "Provider outside allowlist"
	case m.State == "OPEN":
		return "Circuit open"
	case (p.Tools || r.Tools) && !m.Tools:
		return "Tools unsupported"
	case (p.JSON || r.JSON) && !m.JSON:
		return "JSON unsupported"
	case r.Input+r.Output > m.Context:
		return "Context limit exceeded"
	case p.MaxMS > 0 && m.Latency == 0:
		return "Latency unknown"
	case p.MaxMS > 0 && m.Latency > p.MaxMS:
		return "Latency above limit"
	case m.Estimate > r.Remaining:
		return BudgetExclusion
	}
	return ""
}
func (p Policy) Rank(ms []Model, r Request) []Model { rank, _ := p.Decide(ms, r); return rank }
func (p Policy) Decide(ms []Model, r Request) ([]Model, Decision) {
	d := Decision{Strategy: p.Strategy, Requested: r.Model, LocalOnly: p.Local || r.Local || p.Strategy == "local", Candidates: make([]Candidate, len(ms))}
	out := []Model{}
	for index, m := range ms {
		m.TargetIndex = index
		m.Estimate = int64(r.Input)*m.Input + int64(r.Output)*m.Output
		reason := p.exclusion(m, r)
		d.Candidates[index] = Candidate{Model: m.ID, Provider: m.Provider, State: m.State, Estimate: m.Estimate, Excluded: reason}
		if reason != "" {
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
	for i := range out {
		c := &d.Candidates[out[i].TargetIndex]
		c.Score = &out[i].Score
		c.Rank = i + 1
	}
	return out, d
}
func (p Policy) Explain(m Model) string {
	return fmt.Sprintf("%s · %s · score %.3f · privacy, capabilities, context and budget satisfied · %s · reserved %d µUSD", m.ID, p.Strategy, m.Score, m.State, m.Estimate)
}
