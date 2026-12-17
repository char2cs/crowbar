package extkit_test

import (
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
			if tt.actions != nil {
				subject.Actions = tt.actions
			}
			require.ErrorIs(t, session.Rerun(ctx, subject), tt.wantErr)
		})
	}
}
