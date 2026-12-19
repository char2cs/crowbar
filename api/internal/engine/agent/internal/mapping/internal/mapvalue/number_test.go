package mapvalue_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"
)

func TestInt_ReadsANumericLeaf(t *testing.T) {
	got, ok := mapvalue.Int(doc(), p("usage.inputTokens"))
	if !ok || got != 1200 {
		t.Fatalf("got (%d,%v), want (1200,true)", got, ok)
	}
}

func TestFloat_AcceptsEveryNumericShapeAPayloadCanCarry(t *testing.T) {
	d := map[string]any{
		"f64": float64(1.5),
		"f32": float32(2.5),
		"i":   int(3),
		"i64": int64(4),
		"num": json.Number("5.5"),
		"bad": json.Number("not-a-number"),
		"str": "6",
	}
	for _, tc := range []struct {
		path   string
		want   float64
		wantOK bool
	}{
		{"f64", 1.5, true},
		{"f32", 2.5, true},
		{"i", 3, true},
		{"i64", 4, true},
		{"num", 5.5, true},
		{"bad", 0, false},
		{"str", 0, false},
		{"absent", 0, false},
	} {
		got, ok := mapvalue.Float(d, p(tc.path))
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("Float(%q) = (%v,%v), want (%v,%v)", tc.path, got, ok, tc.want, tc.wantOK)
		}
	}
}
