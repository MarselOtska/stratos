package evaluation

import (
	"encoding/json"
	"os"
	"testing"
)

func TestDataset(t *testing.T) {
	b, _ := os.ReadFile("../../scenarios/v1.json")
	var cases []Case
	if json.Unmarshal(b, &cases) != nil || len(cases) != 50 {
		t.Fatal("dataset")
	}
	for _, c := range cases {
		d := Deterministic{}
		if !d.Pass(c, c.Expected) || d.Pass(c, "{}") {
			t.Fatal(c)
		}
	}
}
