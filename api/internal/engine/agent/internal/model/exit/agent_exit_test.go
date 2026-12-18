package exit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
)

func TestAgentExitConstants(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"stopped", exit.Stopped, domain.AgentExitStopped},
		{"exited", exit.Exited, domain.AgentExitExited},
		{"connection lost", exit.ConnectionLost, domain.AgentExitConnectionLost},
		{"transport overflow", exit.TransportOverflow, domain.AgentExitTransportOverflow},
		{"daemon restart", exit.DaemonRestart, domain.AgentExitDaemonRestart},
		{"resume failed", exit.ResumeFailed, domain.AgentExitResumeFailed},
		{"spawn failed", exit.SpawnFailed, domain.AgentExitSpawnFailed},
		{"displaced", exit.Displaced, domain.AgentExitDisplaced},
		{"retracted", exit.Retracted, domain.AgentExitRetracted},
		{"moved", exit.Moved, domain.AgentExitMoved},
		{"rebound", exit.Rebound, domain.AgentExitRebound},
		{"unviewed", exit.Unviewed, domain.AgentExitUnviewed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.got)
		})
	}
}
