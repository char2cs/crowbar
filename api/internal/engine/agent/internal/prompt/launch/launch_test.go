package launch_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type sessionArgs struct{}

func (sessionArgs) ResumeArg(
	d *descriptor.Descriptor,
) (
	string,
	bool,
) {
	return spawn.ResumeArg(d)
}

func (sessionArgs) SessionAssignArg(
	d *descriptor.Descriptor,
) (
	string,
	bool,
) {
	return spawn.SessionAssignArg(d)
}

func descriptorOf(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New("").Get(t.Context(), id, nil)
	require.NoError(t, err)
	return d
}

func TestSessionLaunchStepsPassTheSessionAsTheProviderDeclares(t *testing.T) {
	assign, err := ledger.NewRow(ledger.KindSessionBound, "", "", ledger.SessionBound{
		Provider: "claude", SessionID: "s-7", Cause: ledger.CauseAssigned,
	})
	require.NoError(t, err)
	cases := []struct {
		name   string
		launch launch.SessionLaunch
		want   []modelspawn.Step
	}{
		{"nothing to pass", launch.SessionLaunch{}, nil},
		{"a resumed session", launch.SessionLaunch{ResumeID: "s-1"}, []modelspawn.Step{
			{Verb: "pass_arg", Args: map[string]any{"positional": "--resume"}},
			{Verb: "pass_arg", Args: map[string]any{"positional": "s-1"}},
		}},
		{"an assigned session", launch.SessionLaunch{Assign: &assign}, []modelspawn.Step{
			{Verb: "pass_arg", Args: map[string]any{"positional": "--session-id"}},
			{Verb: "pass_arg", Args: map[string]any{"positional": "s-7"}},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.launch.Steps(sessionArgs{}, descriptorOf(t, "claude"))

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSessionLaunchStepsOfAProviderThatDeclaresNoResumeArePassNothing(t *testing.T) {
	got, err := launch.SessionLaunch{ResumeID: "s-1"}.Steps(sessionArgs{}, descriptorOf(t, "hermes"))

	require.NoError(t, err)
	assert.Empty(t, got)
}
