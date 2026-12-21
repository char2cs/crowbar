package presence_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"
)

func TestLiveRunningRequireIdle(t *testing.T) {
	running := presence.NewRunning()
	running.Begin("busy")
	tests := []struct {
		name    string
		threads []string
		wantErr error
	}{
		{"none", nil, nil},
		{"idle", []string{"a", "b"}, nil},
		{"one busy", []string{"a", "busy"}, record.ErrBusy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, presence.RequireIdle(running, tc.threads...), tc.wantErr)
		})
	}
}
