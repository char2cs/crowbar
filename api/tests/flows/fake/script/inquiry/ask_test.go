package inquiry_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/inquiry"

	"github.com/stretchr/testify/require"
)

func TestAskValidate(t *testing.T) {
	tests := []struct {
		name    string
		ask     inquiry.Ask
		wantErr error
	}{
		{name: "single", ask: inquiry.Ask{Message: "ok"}},
		{name: "parallel", ask: inquiry.Ask{Message: "ok", Parallel: 3}},
		{name: "negative parallel", ask: inquiry.Ask{Parallel: -1}, wantErr: contract.ErrNegativeCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.ask.Validate(), tc.wantErr)
		})
	}
}
