package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent"

	"github.com/stretchr/testify/assert"
)

func TestAgentProviderPreference_TableName(t *testing.T) {
	assert.Equal(t, "agent_provider_preferences", agent.ProviderPreference{}.TableName())
}
