package invoke_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestCallValidate(t *testing.T) {
	tests := []struct {
		name    string
		call    invoke.Call
		wantErr error
	}{
		{name: "action", call: invoke.Call{Action: "thread.send"}},
		{name: "missing action", call: invoke.Call{}, wantErr: kind.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.call.Validate(), tc.wantErr)
		})
	}
}

func TestCallExpectFor(t *testing.T) {
	call := invoke.Call{Expect: map[string]any{
		"status":   409,
		"variants": map[string]any{"engine-kill9-prompt": map[string]any{"status": 200}},
	}}
	tests := []struct {
		name    string
		call    invoke.Call
		variant condition.Variant
		want    map[string]any
	}{
		{name: "the override wins", call: call, variant: "engine-kill9-prompt", want: map[string]any{"status": 200}},
		{name: "other variants keep the base", call: call, variant: condition.VariantSteady, want: map[string]any{"status": 409}},
		{name: "no expect", call: invoke.Call{}, variant: condition.VariantSteady},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.call.ExpectFor(tc.variant))
		})
	}
}
