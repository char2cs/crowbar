package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestAgentExitConstants(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"stopped", model.AgentExitStopped, domain.AgentExitStopped},
		{"exited", model.AgentExitExited, domain.AgentExitExited},
		{"connection lost", model.AgentExitConnectionLost, domain.AgentExitConnectionLost},
		{"transport overflow", model.AgentExitTransportOverflow, domain.AgentExitTransportOverflow},
		{"daemon restart", model.AgentExitDaemonRestart, domain.AgentExitDaemonRestart},
		{"resume failed", model.AgentExitResumeFailed, domain.AgentExitResumeFailed},
		{"spawn failed", model.AgentExitSpawnFailed, domain.AgentExitSpawnFailed},
		{"displaced", model.AgentExitDisplaced, domain.AgentExitDisplaced},
		{"retracted", model.AgentExitRetracted, domain.AgentExitRetracted},
		{"moved", model.AgentExitMoved, domain.AgentExitMoved},
		{"rebound", model.AgentExitRebound, domain.AgentExitRebound},
		{"unviewed", model.AgentExitUnviewed, domain.AgentExitUnviewed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.got)
		})
	}
}
