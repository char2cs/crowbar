package dispatch_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
)

func TestPromptAttached_ARunnerWithoutATerminalViewIsNotAttached(t *testing.T) {
	attached := binding.NewAttached[*spawn.AliasDescriptor]()

	assert.False(t, dispatch.NewPromptAttached(attached).Attached("r1"))
}
