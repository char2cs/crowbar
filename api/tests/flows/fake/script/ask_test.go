package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestAskValidate(t *testing.T) {
	tests := []struct {
		name    string
		ask     script.Ask
		wantErr error
	}{
		{name: "single", ask: script.Ask{Message: "ok"}},
		{name: "parallel", ask: script.Ask{Message: "ok", Parallel: 3}},
		{name: "negative parallel", ask: script.Ask{Parallel: -1}, wantErr: script.ErrNegativeCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.ask.Validate(), tc.wantErr)
		})
	}
}
