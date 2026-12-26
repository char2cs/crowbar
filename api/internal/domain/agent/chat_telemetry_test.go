package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent"

	"github.com/stretchr/testify/assert"
)

func TestAgentChatTelemetry_TableName(t *testing.T) {
	assert.Equal(t, "agent_chat_telemetry", agent.ChatTelemetry{}.TableName())
}
