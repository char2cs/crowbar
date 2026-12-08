package descriptor_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestCloneSteps(t *testing.T) {
	source := []descriptor.InjectStep{{Verb: "pass_arg", Args: map[string]any{"arg": "a"}}}

	got := descriptor.CloneSteps(source)
	got[0].Args["arg"] = "mutated"

	assert.Equal(t, "a", source[0].Args["arg"])
	assert.Equal(t, "pass_arg", got[0].Verb)
	assert.Empty(t, descriptor.CloneSteps(nil))
}
