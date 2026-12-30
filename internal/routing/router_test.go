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
