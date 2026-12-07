package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestExpectedValuesCompareAsJSON(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		expect  map[string]any
		wantErr error
	}{
		{name: "integer against float", body: `{"data":{"n":3}}`, expect: map[string]any{"n": 3}},
		{name: "nested object", body: `{"data":{"o":{"a":[1,2]}}}`, expect: map[string]any{"o": map[string]any{"a": []any{1, 2}}}},
		{name: "list order matters", body: `{"data":{"l":[1,2]}}`, expect: map[string]any{"l": []any{2, 1}}, wantErr: variant.ErrUnexpected},
		{name: "string against number", body: `{"data":{"n":3}}`, expect: map[string]any{"n": "3"}, wantErr: variant.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.body = tc.body
			step := scenario.Step{Get: &scenario.Call{Action: "a", Expect: tc.expect}}
			job := jobOf(scenario.VariantSteady, []scenario.Step{step}, []scenario.Check{{Stream: "x"}})
			err := variant.NewPlayer(engine.V1, r).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
