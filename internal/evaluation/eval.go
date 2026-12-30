package evaluation

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

type Case struct{ Category, Prompt, Expected, Rule, Forbidden string }
type Evaluator interface{ Pass(Case, string) bool }
type Deterministic struct{}

func (Deterministic) Pass(c Case, out string) bool {
	out = strings.TrimSpace(out)
	if c.Forbidden != "" && strings.Contains(strings.ToLower(out), strings.ToLower(c.Forbidden)) {
		return false
	}
	switch c.Rule {
	case "json":
		var obj, want map[string]any
		if json.Unmarshal([]byte(out), &obj) != nil || json.Unmarshal([]byte(c.Expected), &want) != nil {
			return false
		}
		for k, v := range want {
			if obj[k] != v {
				return false
			}
		}
		return true
	case "numeric":
		n, e := strconv.ParseFloat(out, 64)
		x, f := strconv.ParseFloat(c.Expected, 64)
		return e == nil && f == nil && math.Abs(x-n) <= .01
	case "contains":
		return strings.Contains(strings.ToLower(out), strings.ToLower(c.Expected))
	case "exact":
		return out == c.Expected
	}
	return false
}
func Interval(k, n int) (float64, float64) {
	if n == 0 {
		return 0, 1
	}
	x := float64(n)
	p := float64(k) / x
	z := 1.96
	d := 1 + z*z/x
	m := (p + z*z/(2*x)) / d
	r := z * math.Sqrt(p*(1-p)/x+z*z/(4*x*x)) / d
	return m - r, m + r
}
