package payload_test

import (
	"encoding/json"
	"testing"
	"time"
)

func TestInt_ReadsANumericLeaf(t *testing.T) {
	got, ok := payloadOf(doc()).Int("usage.inputTokens")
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
		got, ok := payloadOf(d).Float(tc.path)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("Float(%q) = (%v,%v), want (%v,%v)", tc.path, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestTime_ReadsEpochSecondsOrRFC3339AndNothingElse(t *testing.T) {
	d := map[string]any{"epoch": float64(1700000000), "iso": "2026-01-02T03:04:05Z", "bad": "yesterday", "empty": ""}
	if got, ok := payloadOf(d).Time("epoch"); !ok || !got.Equal(time.Unix(1700000000, 0)) {
		t.Errorf("epoch = %v, %v", got, ok)
	}
	if got, ok := payloadOf(d).Time("iso"); !ok || !got.Equal(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Errorf("iso = %v, %v", got, ok)
	}
	for _, path := range []string{"bad", "empty", "absent"} {
		if _, ok := payloadOf(d).Time(path); ok {
			t.Errorf("Time(%q) reported a value", path)
		}
	}
}
