package mapvalue_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"
)

func TestTime_ReadsEpochSecondsOrRFC3339AndNothingElse(t *testing.T) {
	d := map[string]any{"epoch": float64(1700000000), "iso": "2026-01-02T03:04:05Z", "bad": "yesterday", "empty": ""}
	if got, ok := mapvalue.Time(d, p("epoch")); !ok || !got.Equal(time.Unix(1700000000, 0)) {
		t.Errorf("epoch = %v, %v", got, ok)
	}
	if got, ok := mapvalue.Time(d, p("iso")); !ok || !got.Equal(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Errorf("iso = %v, %v", got, ok)
	}
	for _, path := range []string{"bad", "empty", "absent"} {
		if _, ok := mapvalue.Time(d, p(path)); ok {
			t.Errorf("Time(%q) reported a value", path)
		}
	}
}
