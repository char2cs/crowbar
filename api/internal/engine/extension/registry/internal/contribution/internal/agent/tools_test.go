package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/agent"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestFromCopiesTheDeclaredTool(t *testing.T) {
	got := agent.From(manifest.Tool{Name: "status", Description: "d", Schema: "s.json", ReadOnly: true})

	assert.Equal(t, agent.Tool{Name: "status", Description: "d", Schema: "s.json", ReadOnly: true}, got)
}
