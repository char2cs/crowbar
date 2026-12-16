package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestExtOffKeepsTheTreeListedAndOpenable(t *testing.T) {
	const spaces = `{"data":[{"id":"s1"}]}`
	const threads = `{"data":[{"id":"t1"}]}`
	tests := []struct {
		name     string
		variant  scenario.Variant
		sequence []string
		wantErr  error
		wantOps  []string
	}{
		{
			name:     "an unchanged tree opens every thread",
			variant:  scenario.VariantExtOff,
			sequence: []string{spaces, `{"data":{"rows":1}}`, threads, spaces, `{"data":{"rows":1}}`, threads},
			wantOps:  []string{"resolve:thread.get", "do:/thread.get"},
		},
		{
			name:     "no space to compare",
			variant:  scenario.VariantExtOff,
			sequence: []string{`{"data":[]}`},
			wantErr:  variant.ErrEmptyTree,
		},
		{
			name:     "a tree that changed when the extension went off",
			variant:  scenario.VariantExtOff,
			sequence: []string{spaces, `{"data":{"rows":1}}`, threads, spaces, `{"data":{"rows":2}}`, threads},
			wantErr:  variant.ErrTreeChanged,
		},
		{
			name:     "a tree that changed when it came back on",
			variant:  scenario.VariantExtOnAfterOff,
			sequence: []string{spaces, `{"data":{"rows":1}}`, threads, spaces, `{"data":{"rows":1}}`, threads, spaces, `{"data":{"rows":3}}`, threads},
			wantErr:  variant.ErrTreeChanged,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.sequence = tc.sequence
			job := jobOf(tc.variant, []scenario.Step{post("a")}, []scenario.Check{{Stream: "x"}})
			err := variant.NewPlayer(engine.V1, r).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
			require.Subset(t, r.ops(), tc.wantOps)
		})
	}
}
