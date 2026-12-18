package utter_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"

	"github.com/stretchr/testify/require"
)

func TestPostValidate(t *testing.T) {
	tests := []struct {
		name    string
		action  contract.Action
		wantErr error
	}{
		{name: "event", action: utter.Post{Event: "telemetry"}},
		{name: "no event", action: utter.Post{}, wantErr: contract.ErrMissingField},
		{name: "expected reply", action: utter.Post{Event: "telemetry", Reply: 422}},
		{name: "negative reply", action: utter.Post{Event: "telemetry", Reply: -1}, wantErr: contract.ErrNegativeCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.action.Validate(), tc.wantErr)
		})
	}
}
