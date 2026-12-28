package snapshot_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"

	"github.com/stretchr/testify/require"
)

func TestOperation_Unfinished(t *testing.T) {
	tests := []struct {
		state  string
		want   bool
		closed bool
	}{
		{state: "accepted", want: true},
		{state: "running", want: true},
		{state: "succeeded"},
		{state: "failed"},
		{state: "cancelled", closed: true},
	}
	for _, tc := range tests {
		t.Run(tc.state, func(t *testing.T) {
			require.Equal(t, tc.want, snapshot.Operation{State: tc.state}.Unfinished())
			require.Equal(t, tc.closed, snapshot.Operation{State: tc.state}.Closed())
		})
	}
}
