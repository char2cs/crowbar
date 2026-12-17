package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestAgentTerminalWait_Equal(t *testing.T) {
	trust := domain.AgentTerminalWait{Waiting: true, Kind: domain.AgentTerminalWaitTrust, Answers: []domain.AgentTerminalAnswer{{ID: "yes", Keys: "1"}}}
	tests := []struct {
		name  string
		left  domain.AgentTerminalWait
		right domain.AgentTerminalWait
		want  bool
	}{
		{name: "identical waits", left: trust, right: trust, want: true},
		{name: "waiting differs", left: trust, right: domain.AgentTerminalWait{Kind: domain.AgentTerminalWaitTrust, Answers: trust.Answers}},
		{name: "kind differs", left: trust, right: domain.AgentTerminalWait{Waiting: true, Kind: "other", Answers: trust.Answers}},
		{name: "answers differ", left: trust, right: domain.AgentTerminalWait{Waiting: true, Kind: domain.AgentTerminalWaitTrust}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.left.Equal(tt.right))
		})
	}
}
