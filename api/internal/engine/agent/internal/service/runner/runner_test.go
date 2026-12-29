package runner_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/runner"
)

type providerSwitch struct {
	on  map[string]bool
	err error
}

func (s providerSwitch) MCPEnabled(
	_ context.Context,
	providerID string,
) (
	bool,
	error,
) {
	return s.on[providerID], s.err
}

func TestRunnersToolsEnabled(t *testing.T) {
	errLookup := errors.New("boom")
	tests := []struct {
		name     string
		tools    providerSwitch
		provider string
		want     bool
		wantErr  error
	}{
		{"on", providerSwitch{on: map[string]bool{"claude": true}}, "claude", true, nil},
		{"off", providerSwitch{on: map[string]bool{"claude": true}}, "codex", false, nil},
		{"lookup fails", providerSwitch{err: errLookup}, "claude", false, errLookup},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := runner.New(runner.Deps{Tools: tc.tools})

			got, err := built.ToolsEnabled(t.Context(), tc.provider)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
