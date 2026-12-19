package state_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func TestOfDefaultsAnUnsetStateToReady(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"unset", "", state.Ready},
		{"pending", state.Pending, state.Pending},
		{"running", state.Running, state.Running},
		{"failed", state.Failed, state.Failed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, state.Of(record.Record{State: tc.in}))
		})
	}
}
