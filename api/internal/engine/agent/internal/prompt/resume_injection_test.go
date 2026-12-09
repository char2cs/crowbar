package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func TestSessionLaunchStepsPassTheSessionAsTheProviderDeclares(t *testing.T) {
	assign, err := ledger.NewRow(ledger.KindSessionBound, "", "", ledger.SessionBound{
		Provider: "claude", SessionID: "s-7", Cause: ledger.CauseAssigned,
	})
	require.NoError(t, err)
	cases := []struct {
		name   string
		launch prompt.SessionLaunch
		want   []model.SpawnStep
	}{
		{"nothing to pass", prompt.SessionLaunch{}, nil},
		{"a resumed session", prompt.SessionLaunch{ResumeID: "s-1"}, []model.SpawnStep{
			{Verb: "pass_arg", Args: map[string]any{"positional": "--resume"}},
			{Verb: "pass_arg", Args: map[string]any{"positional": "s-1"}},
		}},
		{"an assigned session", prompt.SessionLaunch{Assign: &assign}, []model.SpawnStep{
			{Verb: "pass_arg", Args: map[string]any{"positional": "--session-id"}},
			{Verb: "pass_arg", Args: map[string]any{"positional": "s-7"}},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.launch.Steps(plans{}, descriptorOf(t, "claude"))

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSessionLaunchStepsOfAProviderThatDeclaresNoResumeArePassNothing(t *testing.T) {
	got, err := prompt.SessionLaunch{ResumeID: "s-1"}.Steps(plans{}, descriptorOf(t, "hermes"))

	require.NoError(t, err)
	assert.Empty(t, got)
}
