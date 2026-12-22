package handoffcorpus_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/tests/migration/handoffcorpus"
)

func echo(
	records interface {
		Workspaces(ctx context.Context) ([]legacy.Workspace, error)
		Repos(ctx context.Context) ([]legacy.Repository, error)
	},
	placements interface {
		Chats(ctx context.Context) ([]tree.Chat, []string, error)
	},
	ledger handoffrecord.Ledger,
	store interface {
		Put(
			ctx context.Context,
			key string,
			value []byte,
		) error
	},
) apply.Routine {
	return apply.Routine{Apply: func(
		ctx context.Context,
		_ step.Env,
		_ *savepoint.Checkpoints,
	) (
		tally.Counts,
		error,
	) {
		repos, err := records.Repos(ctx)
		if err != nil {
			return nil, err
		}
		workspaces, err := records.Workspaces(ctx)
		if err != nil {
			return nil, err
		}
		chats, _, err := placements.Chats(ctx)
		if err != nil {
			return nil, err
		}
		rows, err := ledger.Rows(ctx, "c")
		if err != nil {
			return nil, err
		}
		return tally.Counts{"repos": int64(len(repos)), "workspaces": int64(len(workspaces)), "chats": int64(len(chats)), "rows": int64(len(rows))}, store.Put(ctx, "k", []byte(`{}`))
	}}
}

func TestRunHandoff_AppliesTheRoutineTwiceOverTheCase(t *testing.T) {
	got := handoffcorpus.RunHandoff(t, handoffcorpus.HandoffCase{
		Workspaces: []legacy.Workspace{{ID: "w"}},
		Chats:      []tree.Chat{{ID: "c"}},
		Ledgers:    handoffcorpus.LedgerFake{},
		Viewed:     "{}",
	}, echo)

	require.NoError(t, got.Err)
	handoffcorpus.RequireHandoff(t, got, map[string]string{"k": "{}"}, tally.Counts{"repos": 1, "workspaces": 1, "chats": 1, "rows": 0})
	assert.True(t, *handoffcorpus.LockHeld())
	assert.False(t, *handoffcorpus.Released())
}
