package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestDecoded_TrimsThePathAndTheInnerSelector(t *testing.T) {
	branch := spec.Decoded(" tool_response ", " agent_id ")

	assert.Equal(t, "tool_response", branch.Source())
	assert.Equal(t, "agent_id", branch.Inner())
	assert.Nil(t, branch.Regexp())
	assert.Nil(t, branch.Parts())
}
