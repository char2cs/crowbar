package extkit_test

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

func TestRerun(t *testing.T) {
	tests := []struct {
		name    string
		bug     string
		actions []string
		wantErr error
	}{
		{name: "an extension that checks state before acting"},
		{name: "a duplicate effect after a partial failure", bug: model.DupBug, wantErr: tree.ErrChanged},
		{name: "an action the state refuses the same way on a replayed key", actions: []string{model.StaleAction}},
		{name: "an action that refuses differently on a replayed key", bug: model.DriftBug, actions: []string{model.StaleAction}, wantErr: tree.ErrChanged},
		{name: "an action refused when clean but accepted after a crash", actions: []string{model.FlakyAction}, wantErr: client.ErrCall},
		{name: "an armed fact that never fires leaves the shutdown clean", bug: model.ShutdownBug, actions: []string{model.StaleAction}},
		{name: "an engine that dies at the armed fact as it is disarmed", bug: model.LateKillBug, actions: []string{model.StaleAction}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess, subj := fake.Subject(t, tt.bug)
			subj.Actions = actionsOr(tt.actions, subj.Actions)
			require.ErrorIs(t, extkit.Rerun(ctx, sess, subj), tt.wantErr)
		})
	}
}

func TestRerunLeavesNoSpaceOpen(t *testing.T) {
	ctx, sess, subj := fake.Subject(t, "")
	require.NoError(t, extkit.Rerun(ctx, sess, subj))
	require.Empty(t, model.ReadState(t, sess).Spaces)
}

func actionsOr(
	actions []string,
	fallback []string,
) []string {
	if actions != nil {
		return actions
	}
	return fallback
}

func TestRerunPreparesAndAimsTheActionsOfTheSubject(t *testing.T) {
	tests := []struct {
		name   string
		action string
		mutate func(*manifest.Subject)
		check  func(*testing.T, model.State)
	}{
		{
			name:   "setup seeds only the space of its own action",
			action: "sample.noop",
			mutate: func(
				subj *manifest.Subject,
			) {
				subj.Setup = map[string][]session.Action{
					"sample.noop": {{ID: "sample.make", Values: json.RawMessage(`{"name":"prepared"}`), Origin: session.OriginUser}},
				}
			},
			check: func(
				t *testing.T,
				state model.State,
			) {
				t.Helper()
				require.Contains(t, model.OwnerKeys(state), "board-prepared")
			},
		},
		{
			name:   "setup of another action leaves the space as seeded",
			action: "sample.noop",
			mutate: func(
				subj *manifest.Subject,
			) {
				subj.Setup = map[string][]session.Action{
					"sample.make": {{ID: "sample.make", Values: json.RawMessage(`{"name":"prepared"}`), Origin: session.OriginUser}},
				}
			},
			check: func(
				t *testing.T,
				state model.State,
			) {
				t.Helper()
				require.NotContains(t, model.OwnerKeys(state), "board-prepared")
			},
		},
		{
			name:   "a call resolves its tokens against the seeded space",
			action: "sample.make",
			mutate: func(
				subj *manifest.Subject,
			) {
				subj.Calls = map[string]session.Action{
					"sample.make": {ID: "sample.make", Values: json.RawMessage(`{"name":"{space.id}"}`)},
				}
			},
			check: func(
				t *testing.T,
				state model.State,
			) {
				t.Helper()
				require.True(t, slices.ContainsFunc(model.OwnerKeys(state), func(key string) bool {
					number, found := strings.CutPrefix(key, "board-s")
					_, numbered := strconv.Atoi(number)
					return found && numbered == nil
				}))
			},
		},
		{
			name:   "an action that opens a core target without a call is left to the shell",
			action: "sample.make",
			mutate: func(
				subj *manifest.Subject,
			) {
				subj.Opening = []string{"sample.make"}
				subj.Inputs = map[string]json.RawMessage{"sample.make": json.RawMessage(`{"name":"ran"}`)}
			},
			check: func(
				t *testing.T,
				state model.State,
			) {
				t.Helper()
				require.NotContains(t, model.OwnerKeys(state), "board-ran")
			},
		},
		{
			name:   "an action that opens a core target and has a call is rerun",
			action: "sample.make",
			mutate: func(
				subj *manifest.Subject,
			) {
				subj.Opening = []string{"sample.make"}
				subj.Calls = map[string]session.Action{"sample.make": {ID: "sample.make", Values: json.RawMessage(`{"name":"ran"}`)}}
			},
			check: func(
				t *testing.T,
				state model.State,
			) {
				t.Helper()
				require.Contains(t, model.OwnerKeys(state), "board-ran")
			},
		},
		{
			name:   "a retry action goes through the thread's retry",
			action: "sample.retry",
			mutate: func(
				subj *manifest.Subject,
			) {
				subj.Pending = []string{"hello"}
				subj.Calls = map[string]session.Action{"sample.retry": {ID: "sample.retry", ThreadID: "{thread.id}"}}
			},
			check: func(
				t *testing.T,
				state model.State,
			) {
				t.Helper()
				require.NotEmpty(t, state.Retried)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess, subj := fake.Subject(t, "")
			subj.Actions = []string{tt.action}
			tt.mutate(&subj)

			require.NoError(t, extkit.Rerun(ctx, sess, subj))

			tt.check(t, model.ReadState(t, sess))
		})
	}
}
