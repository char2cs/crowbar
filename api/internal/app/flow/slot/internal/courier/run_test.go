package courier_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/collection"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/inquiry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

func TestPullReportsFailuresPerExtension(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want collection.Status
	}{
		{"deadline is a timeout", context.DeadlineExceeded, collection.StatusTimedOut},
		{"wall clock is a timeout", budget.ErrWallClock, collection.StatusTimedOut},
		{"anything else is a failure", errBoom, collection.StatusFailed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			answers := readyAnswers(t)
			answers[repoExt] = answer{err: tc.err}
			r := newRig(t, answers, &fakeClock{})

			got, err := r.flow.Pull(t.Context(), inquiry.Query{Space: spaceID, Folder: repoDir, Mode: "new"})

			require.NoError(t, err)
			require.Equal(t, repoExt, got[0].Extension)
			require.Equal(t, tc.want, got[0].Status)
			require.Equal(t, collection.StatusReady, got[1].Status)
		})
	}
}
