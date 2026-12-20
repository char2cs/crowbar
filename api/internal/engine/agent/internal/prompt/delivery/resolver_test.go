package delivery_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func stepped(
	*mapping.AliasDescriptor,
) (
	[]spawn.Step,
	bool,
) {
	return []spawn.Step{{}}, true
}

func stepless(
	*mapping.AliasDescriptor,
) (
	[]spawn.Step,
	bool,
) {
	return []spawn.Step{{}}, false
}

func newResolver(
	t *testing.T,
	steps func(*mapping.AliasDescriptor) ([]spawn.Step, bool),
) *delivery.Resolver {
	t.Helper()
	return delivery.NewResolver(delivery.Deps{
		Plan: func(
			context.Context,
			string,
			*mapping.AliasDescriptor,
		) (
			modeldelivery.SessionLaunch,
			error,
		) {
			return modeldelivery.SessionLaunch{}, nil
		},
		Require: func(
			context.Context,
			string,
			model.Runner,
			*mapping.AliasDescriptor,
		) error {
			return nil
		},
		FreshSteps:  steps,
		ResumeSteps: steps,
		ResumeArg: func(*mapping.AliasDescriptor) (
			string,
			bool,
		) {
			return "--resume", true
		},
		Handoff: delivery.NewHandoff(newLedger(), &handoffs{}),
	})
}

func TestResolverResolve_PlansTheProvidersPromptDelivery(t *testing.T) {
	tests := []struct {
		name      string
		provider  string
		wantSteps bool
	}{
		{"a terminal provider gets prompt steps", "claude", true},
		{"an api provider gets none", "hermes", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d, err := descriptor.New("").Get(t.Context(), tc.provider, nil)
			require.NoError(t, err)

			planned, err := newResolver(t, stepped).Resolve(t.Context(), threadID, tc.provider, model.Runner{}, d)

			require.NoError(t, err)
			assert.Equal(t, tc.provider, planned.Provider)
			assert.Equal(t, tc.wantSteps, len(planned.Steps) > 0)
			assert.False(t, planned.Resuming)
		})
	}
}

func TestResolverResolve_ATerminalProviderWithoutStepsIsUnsupported(t *testing.T) {
	d, err := descriptor.New("").Get(t.Context(), "claude", nil)
	require.NoError(t, err)

	_, err = newResolver(t, stepless).Resolve(t.Context(), threadID, "claude", model.Runner{}, d)

	require.ErrorIs(t, err, submission.ErrUnsupported)
}
