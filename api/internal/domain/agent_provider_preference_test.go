package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestAgentProviderPreference_TableName(t *testing.T) {
	assert.Equal(t, "agent_provider_preferences", domain.AgentProviderPreference{}.TableName())
}
