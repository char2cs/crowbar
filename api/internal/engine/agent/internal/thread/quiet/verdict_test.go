package quiet_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
)

func TestVerdictWorking(t *testing.T) {
	tests := []struct {
		name  string
		state background.State
		want  bool
	}{
		{name: "working", state: background.StateWorking, want: true},
		{name: "waiting is not working", state: background.StateWaiting},
		{name: "quiet is not working", state: background.StateQuiet},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, quiet.Verdict{State: tc.state}.Working())
		})
	}
}

func TestVerdictQuiet(t *testing.T) {
	tests := []struct {
		name  string
		state background.State
		want  bool
	}{
		{name: "quiet", state: background.StateQuiet, want: true},
		{name: "working is not", state: background.StateWorking},
		{name: "waiting is not", state: background.StateWaiting},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, quiet.Verdict{State: tc.state}.Quiet())
		})
	}
}
