package model_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/domain/agent"

	"github.com/stretchr/testify/assert"
)

func TestAgentExitConstants(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"stopped", model.AgentExitStopped, agent.ExitStopped},
		{"exited", model.AgentExitExited, agent.ExitExited},
		{"connection lost", model.AgentExitConnectionLost, agent.ExitConnectionLost},
		{"transport overflow", model.AgentExitTransportOverflow, agent.ExitTransportOverflow},
		{"daemon restart", model.AgentExitDaemonRestart, agent.ExitDaemonRestart},
		{"resume failed", model.AgentExitResumeFailed, agent.ExitResumeFailed},
		{"spawn failed", model.AgentExitSpawnFailed, agent.ExitSpawnFailed},
		{"displaced", model.AgentExitDisplaced, agent.ExitDisplaced},
		{"retracted", model.AgentExitRetracted, agent.ExitRetracted},
		{"moved", model.AgentExitMoved, agent.ExitMoved},
		{"rebound", model.AgentExitRebound, agent.ExitRebound},
		{"unviewed", model.AgentExitUnviewed, agent.ExitUnviewed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.got)
		})
	}
}
