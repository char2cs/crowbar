package running_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadrunning "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/running"
)

func TestLiveRunningBeginEnd(t *testing.T) {
	running := threadrunning.NewRunning()
	assert.False(t, running.Is("t1"))
	assert.False(t, running.End("t1"))

	assert.True(t, running.Begin("t1"))
	assert.False(t, running.Begin("t1"))
	assert.True(t, running.Is("t1"))
	assert.False(t, running.Is("t2"))

	assert.True(t, running.End("t1"))
	assert.False(t, running.Is("t1"))
}

func TestLiveRunningRequireIdle(t *testing.T) {
	running := threadrunning.NewRunning()
	running.Begin("busy")
	tests := []struct {
		name    string
		threads []string
		wantErr error
	}{
		{"none", nil, nil},
		{"idle", []string{"a", "b"}, nil},
		{"one busy", []string{"a", "busy"}, fault.ErrBusy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, running.RequireIdle(tc.threads...), tc.wantErr)
		})
	}
}
