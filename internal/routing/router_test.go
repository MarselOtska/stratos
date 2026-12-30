package routing

import "testing"

func TestEligibility(t *testing.T) {
	ms := []Model{{ID: "external", Provider: "cloud", Context: 100, Quality: 1, Weight: 1}, {ID: "local", Local: true, Provider: "mock", Context: 100, Weight: 1}}
	for _, strategy := range Strategies {
		p := Policy{Strategy: strategy, Allow: []string{"mock"}}
		for _, r := range []Request{{Model: "stratos-auto", Local: true}, {Model: "external"}, {Model: "stratos-auto", Tools: true}, {Model: "stratos-auto", Input: 101}} {
			got := p.Rank(ms, r)
			if r.Local {
				if len(got) != 1 || got[0].ID != "local" {
					t.Fatal(strategy)
				}
			} else if len(got) != 0 {
				t.Fatal(strategy, r)
			}
		}
	}
}

func TestExclusionReasons(t *testing.T) {
	base := Model{ID: "a", Provider: "local", State: "CLOSED", Context: 100, Input: 3, Weight: 1}
	for _, tc := range []struct {
		change func(*Model, *Policy, *Request)
		reason string
	}{
		{func(m *Model, p *Policy, r *Request) { r.Model = "b" }, "Different model requested"},
		{func(m *Model, p *Policy, r *Request) { m.State = "OPEN" }, "Circuit open"},
		{func(m *Model, p *Policy, r *Request) { p.Allow = []string{"other"} }, "Provider outside allowlist"},
		{func(m *Model, p *Policy, r *Request) { p.Local = true }, "Local only"},
		{func(m *Model, p *Policy, r *Request) { p.Tools = true }, "Tools unsupported"},
		{func(m *Model, p *Policy, r *Request) { r.JSON = true }, "JSON unsupported"},
		{func(m *Model, p *Policy, r *Request) { r.Output = 101 }, "Context limit exceeded"},
		{func(m *Model, p *Policy, r *Request) { p.MaxMS = 10 }, "Latency unknown"},
		{func(m *Model, p *Policy, r *Request) { p.MaxMS = 10; m.Latency = 11 }, "Latency above limit"},
		{func(m *Model, p *Policy, r *Request) { r.Remaining = 2 }, "Insufficient budget"},
	} {
		m := base
		p := Policy{Strategy: "weighted"}
		r := Request{Model: "stratos-auto", Input: 1, Remaining: 100}
		tc.change(&m, &p, &r)
		rank, d := p.Decide([]Model{m}, r)
		c := d.Candidates[0]
		if len(rank) != 0 || c.Score != nil || c.Rank != 0 || c.Excluded != tc.reason {
			t.Errorf("%s: %+v", tc.reason, c)
		}
	}
}
