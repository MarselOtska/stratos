package evaluation

import "testing"

func TestObject(t *testing.T) {
	for s, want := range map[string]bool{`{"x":true}`: true, " {}\n": true, `null`: false, `[1]`: false, `{}{}`: false, `{"x":`: false, `"x"`: false} {
		if Object(s) != want {
			t.Errorf("%q", s)
		}
	}
}
func TestShadowPopulations(t *testing.T) {
	valid := Measurement{Object: true, Status: "ok", MS: 10, Input: 3, Output: 4, Cost: 14}
	invalid := Measurement{Status: "ok", MS: 20, Input: 2, Output: 1, Cost: 3}
	failed := Measurement{Status: "failed", MS: 100}
	pairs := []Pair{Compare(valid, valid, true), Compare(valid, invalid, true), Compare(invalid, valid, true), Compare(invalid, invalid, true), Compare(invalid, invalid, false), Compare(valid, failed, true)}
	for i, want := range []string{Match, Regression, Improvement, BothInvalid, Operational, Failed} {
		if pairs[i].Result != want {
			t.Fatal(pairs[i])
		}
	}
	s := Summarize(pairs)
	if s.Checked != 4 || s.Passed != 2 || s.Failures != 1 || s.Successful != 5 || s.Pairs != 6 || s.Regressions != 1 || s.Improvements != 1 || s.PrimaryMS != 16 || s.ShadowMS != 16 || s.PrimaryCost != 37 || s.ShadowCost != 37 || s.PrimaryTokens != 23 || s.Lower >= .5 || s.Upper <= .5 {
		t.Fatal(s)
	}
	if s := Summarize(nil); s.Checked != 0 || s.Upper != 0 {
		t.Fatal(s)
	}
}
