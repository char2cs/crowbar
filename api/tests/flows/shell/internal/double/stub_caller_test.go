package double_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

func TestStubCallerRecordsEachCallAndAnswersWithItsReply(t *testing.T) {
	tests := []struct {
		name    string
		caller  *double.StubCaller
		wantErr error
	}{
		{"answers", &double.StubCaller{Reply: wire.Reply{Status: "ok"}}, nil},
		{"fails", &double.StubCaller{Err: double.ErrDriver}, double.ErrDriver},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reply, err := tc.caller.Call(context.Background(), "keys", map[string]any{"chord": "a"})
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.caller.Reply, reply)
			require.Equal(t, []double.SentCall{{Op: "keys", Fields: map[string]any{"chord": "a"}}}, tc.caller.Sent)
		})
	}
}
