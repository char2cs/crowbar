package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func TestOpenRegistry_AndToolset(t *testing.T) {
	built := openThrough(t,
		stack.Step{Name: "registry", Open: stack.Plain(OpenRegistry)},
		stack.Step{Name: "toolset", Open: stack.Plain(OpenToolset)},
	)

	assert.NotNil(t, built.Registry)
	assert.NotNil(t, built.Toolset)
}
