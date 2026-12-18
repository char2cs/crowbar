package moveplan_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handofffix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/movefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/threadfix"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestMoveImpl_ResolvesTheTargetFolderOfAMove(t *testing.T) {
	tests := map[string]struct {
		to   string
		want map[domain.ThreadID]string
	}{
		"a worktree is its own folder":                 {to: "w1", want: map[domain.ThreadID]string{"c2": "w1"}},
		"a placeholder is its own folder":              {to: "w3", want: map[domain.ThreadID]string{"c2": "w3"}},
		"a merged checkout is its repo folder":         {to: "dw1", want: map[domain.ThreadID]string{"c2": "r1"}},
		"a checkout of a repo outside the projects":    {to: "dw2", want: map[domain.ThreadID]string{"c2": "r2"}},
		"a deleted workspace has no folder":            {to: "w9", want: map[domain.ThreadID]string{}},
		"the home workspace has no folder":             {to: "home1", want: map[domain.ThreadID]string{}},
		"a workspace that never existed has no folder": {to: "nowhere", want: map[domain.ThreadID]string{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			moves := movefix.NewRecordedMoves()

			require.NoError(t, movefix.RunMoves(t, h, threadfix.NewThreadsCorpus(t, h), handofffix.LedgerFake{"c2": movefix.PlainMove(t, tc.to)}, moves))

			assert.Equal(t, tc.want, moves.Moves)
		})
	}
}
