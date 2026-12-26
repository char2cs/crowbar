package mcpinject_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSweepLeftoversOnAnEmptyHome(t *testing.T) {
	require.NoError(t, mcpinject.SweepLeftovers(t.TempDir(), "mcp.json"))
}

func TestConstructorsBuild(t *testing.T) {
	tests := []struct {
		name string
		got  any
	}{
		{"injector", mcpinject.New(nil, stubs{}, stubs{}, mcpinject.NewRelayBindings(), stubs{})},
		{"relay bindings", mcpinject.NewRelayBindings()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.NotNil(t, tc.got)
		})
	}
}

type stubs struct{}

func (stubs) MCPEnabled(
	context.Context,
	string,
) (
	bool,
	error,
) {
	return true, nil
}

func (stubs) URL() (
	string,
	error,
) {
	return "", nil
}

func (stubs) Get(
	context.Context,
	string,
) (
	*descriptor.Descriptor,
	error,
) {
	return nil, nil
}
