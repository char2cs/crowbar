package extkit_test

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestRerun(t *testing.T) {
	tests := []struct {
		name    string
		bug     string
		actions []string
		wantErr error
	}{
		{name: "an extension that checks state before acting"},
		{name: "a duplicate effect after a partial failure", bug: dupBug, wantErr: extkit.ErrChanged},
		{name: "an action the state refuses the same way on a replayed key", actions: []string{staleAction}},
		{name: "an action that refuses differently on a replayed key", bug: driftBug, actions: []string{staleAction}, wantErr: extkit.ErrChanged},
		{name: "an action refused when clean but accepted after a crash", actions: []string{flakyAction}, wantErr: extkit.ErrCall},
		{name: "an armed fact that never fires leaves the shutdown clean", bug: shutdownBug, actions: []string{staleAction}},
		{name: "an engine that dies at the armed fact after the grace", bug: lateKillBug, actions: []string{staleAction}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, tt.bug)
			subject.Actions = actionsOr(tt.actions, subject.Actions)
			require.ErrorIs(t, session.Rerun(ctx, subject), tt.wantErr)
		})
	}
}

func TestRerunLeavesNoSpaceOpen(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	require.NoError(t, session.Rerun(ctx, subject))
	require.Empty(t, readWorld(t, session).Spaces)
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
		mutate func(*extkit.RerunSubject)
		check  func(*testing.T, fakeWorld)
	}{
		{
			name:   "setup seeds only the space of its own action",
			action: "sample.noop",
			mutate: func(
				subject *extkit.RerunSubject,
			) {
				subject.Setup = map[string][]extkit.HarnessAction{
					"sample.noop": {{ID: "sample.make", Values: json.RawMessage(`{"name":"prepared"}`), Origin: extkit.OriginUser}},
				}
			},
			check: func(
				t *testing.T,
				world fakeWorld,
			) {
				require.Contains(t, ownerKeys(world), "board-prepared")
			},
		},
		{
			name:   "setup of another action leaves the space as seeded",
			action: "sample.noop",
			mutate: func(
				subject *extkit.RerunSubject,
			) {
				subject.Setup = map[string][]extkit.HarnessAction{
					"sample.make": {{ID: "sample.make", Values: json.RawMessage(`{"name":"prepared"}`), Origin: extkit.OriginUser}},
				}
			},
			check: func(
				t *testing.T,
				world fakeWorld,
			) {
				require.NotContains(t, ownerKeys(world), "board-prepared")
			},
		},
		{
			name:   "a call resolves its tokens against the seeded space",
			action: "sample.make",
			mutate: func(
				subject *extkit.RerunSubject,
			) {
				subject.Calls = map[string]extkit.HarnessAction{
					"sample.make": {ID: "sample.make", Values: json.RawMessage(`{"name":"{space.id}"}`)},
				}
			},
			check: func(
				t *testing.T,
				world fakeWorld,
			) {
				require.True(t, slices.ContainsFunc(ownerKeys(world), func(key string) bool {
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
				subject *extkit.RerunSubject,
			) {
				subject.Opening = []string{"sample.make"}
				subject.Inputs = map[string]json.RawMessage{"sample.make": json.RawMessage(`{"name":"ran"}`)}
			},
			check: func(
				t *testing.T,
				world fakeWorld,
			) {
				require.NotContains(t, ownerKeys(world), "board-ran")
			},
		},
		{
			name:   "an action that opens a core target and has a call is rerun",
			action: "sample.make",
			mutate: func(
				subject *extkit.RerunSubject,
			) {
				subject.Opening = []string{"sample.make"}
				subject.Calls = map[string]extkit.HarnessAction{"sample.make": {ID: "sample.make", Values: json.RawMessage(`{"name":"ran"}`)}}
			},
			check: func(
				t *testing.T,
				world fakeWorld,
			) {
				require.Contains(t, ownerKeys(world), "board-ran")
			},
		},
		{
			name:   "a retry action goes through the thread's retry",
			action: "sample.retry",
			mutate: func(
				subject *extkit.RerunSubject,
			) {
				subject.Pending = []string{"hello"}
				subject.Calls = map[string]extkit.HarnessAction{"sample.retry": {ID: "sample.retry", ThreadID: "{thread.id}"}}
			},
			check: func(
				t *testing.T,
				world fakeWorld,
			) {
				require.NotEmpty(t, world.Retried)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, "")
			subject.Actions = []string{tt.action}
			tt.mutate(&subject)

			require.NoError(t, session.Rerun(ctx, subject))

			tt.check(t, readWorld(t, session))
		})
	}
}
