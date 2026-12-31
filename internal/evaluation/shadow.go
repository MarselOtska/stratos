package evaluation

import (
	"encoding/json"
	"strings"
	"time"
)

// Measurement deliberately excludes text, tools and request metadata.
type Measurement struct {
	Provider, Model string
	MS              float64
	Input, Output   int
	Cost            int64
	Confirmed       bool
	Status          string
	Object          bool
}
type Pair struct {
	ID, Run, Rule, Strategy, Result string
	At                              time.Time
	Sample                          float64
	Primary, Shadow                 Measurement
}

const (
	Regression  = "Regression"
	Improvement = "Improvement"
	BothInvalid = "Both invalid"
	Match       = "Both valid"
	Operational = "Timing only"
	Failed      = "Shadow failed"
)

// Object validates the requested top-level shape without retaining any fields.
func Object(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "{") && json.Valid([]byte(s))
}

func Compare(primary, shadow Measurement, object bool) Pair {
	p := Pair{Primary: primary, Shadow: shadow, Rule: "operational-v1", Result: Operational}
	if object {
		p.Rule = "json-object-v1"
	}
	switch {
	case shadow.Status != "ok":
		p.Result = Failed
	case !object:
	case primary.Object && shadow.Object:
		p.Result = Match
	case primary.Object:
		p.Result = Regression
	case shadow.Object:
		p.Result = Improvement
	default:
		p.Result = BothInvalid
	}
	return p
}

type Summary struct {
	Pairs, Successful, Failures, Checked, Passed, Regressions, Improvements int
	Lower, Upper                                                            float64
	PrimaryMS, ShadowMS                                                     float64
	PrimaryCost, ShadowCost                                                 int64
	PrimaryTokens, ShadowTokens                                             int64
}

func Summarize(pairs []Pair) Summary {
	var s Summary
	for _, p := range pairs {
		s.Pairs++
		if p.Shadow.Status != "ok" {
			s.Failures++
			continue
		}
		s.Successful++
		s.PrimaryMS += p.Primary.MS
		s.ShadowMS += p.Shadow.MS
		s.PrimaryCost += p.Primary.Cost
		s.ShadowCost += p.Shadow.Cost
		s.PrimaryTokens += int64(p.Primary.Input + p.Primary.Output)
		s.ShadowTokens += int64(p.Shadow.Input + p.Shadow.Output)
		if p.Rule != "json-object-v1" {
			continue
		}
		s.Checked++
		if p.Shadow.Object {
			s.Passed++
		}
		if p.Result == Regression {
			s.Regressions++
		}
		if p.Result == Improvement {
			s.Improvements++
		}
	}
	if s.Successful > 0 {
		s.PrimaryMS /= float64(s.Successful)
		s.ShadowMS /= float64(s.Successful)
	}
	if s.Checked > 0 {
		lo, hi := Interval(s.Passed, s.Checked)
		s.Lower = max(0, lo)
		s.Upper = min(1, hi)
	}
	return s
}
