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
		{name: "an action the state refuses the same way after a crash", actions: []string{staleAction}},
		{name: "an action that refuses differently after a crash", bug: driftBug, actions: []string{staleAction}, wantErr: extkit.ErrCall},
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
