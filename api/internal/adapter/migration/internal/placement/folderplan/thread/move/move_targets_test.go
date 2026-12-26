package move_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/handoffcorpus"
	"github.com/char2cs/crowbar/api/tests/migration/threadcorpus"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestMoveImpl_ResolvesTheTargetFolderOfAMove(t *testing.T) {
	tests := map[string]struct {
		to   string
		want map[thread.ID]string
	}{
		"a worktree is its own folder":                 {to: "w1", want: map[thread.ID]string{"c2": "w1"}},
		"a placeholder is its own folder":              {to: "w3", want: map[thread.ID]string{"c2": "w3"}},
		"a merged checkout is its repo folder":         {to: "dw1", want: map[thread.ID]string{"c2": "r1"}},
		"a checkout of a repo outside the projects":    {to: "dw2", want: map[thread.ID]string{"c2": "r2"}},
		"a deleted workspace has no folder":            {to: "w9", want: map[thread.ID]string{}},
		"the home workspace has no folder":             {to: "home1", want: map[thread.ID]string{}},
		"a workspace that never existed has no folder": {to: "nowhere", want: map[thread.ID]string{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			moves := threadcorpus.NewRecordedMoves()

			require.NoError(t, RunMoves(t, h, threadcorpus.NewThreadsCorpus(t, h), handoffcorpus.LedgerFake{"c2": threadcorpus.PlainMove(t, tc.to)}, moves))

			assert.Equal(t, tc.want, moves.Moves)
		})
	}
}
