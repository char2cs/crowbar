package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
)

func TestOperation_Unfinished(t *testing.T) {
	tests := []struct {
		state string
		want  bool
	}{
		{state: "accepted", want: true},
		{state: "running", want: true},
		{state: "succeeded"},
		{state: "failed"},
	}
	for _, tc := range tests {
		t.Run(tc.state, func(t *testing.T) {
			require.Equal(t, tc.want, killwrite.Operation{State: tc.state}.Unfinished())
		})
	}
}
