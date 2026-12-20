package presence_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLiveRunningBeginEnd(t *testing.T) {
	running := presence.NewRunning()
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
			require.ErrorIs(t, running.RequireIdle(tc.threads...), tc.wantErr)
		})
	}
}
