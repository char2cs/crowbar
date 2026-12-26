package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

func TestAgentModelManifestFetch_TableName(t *testing.T) {
	assert.Equal(t, "agent_model_manifest_fetches", agent.ModelManifestFetch{}.TableName())
}
