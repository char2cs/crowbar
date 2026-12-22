package handoffrecord_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/tests/migration/foldercorpus"
	"github.com/char2cs/crowbar/api/tests/migration/handoffcorpus"
	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"
)

func TestHandoffImpl_KeysRecordsByOwnerKey(t *testing.T) {
	locked := legacy.StatusLocked
	tests := map[string]struct {
		workspaces []legacy.Workspace
		want       map[string]string
		counts     tally.Counts
	}{
		"a worktree is keyed by its path": {
			workspaces: []legacy.Workspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", Status: locked}},
			want:       map[string]string{"locks/repo:/repo/wt:/wt/a": `{"lockOverride":true}`},
			counts:     tally.Counts{"lock-overrides": 1},
		},
		"a placeholder with no path is keyed by branch": {
			workspaces: []legacy.Workspace{{ID: "w1", RepositoryID: "r1", RefName: "held", Provisioning: legacy.Placeholder, Status: locked}},
			want:       map[string]string{"locks/repo:/repo/branch:held": `{"lockOverride":true}`},
			counts:     tally.Counts{"lock-overrides": 1},
		},
		"a workspace with no path is keyed by branch": {
			workspaces: []legacy.Workspace{{ID: "w1", RepositoryID: "r1", RefName: "fallback", Status: locked}},
			want:       map[string]string{"locks/repo:/repo/branch:fallback": `{"lockOverride":true}`},
			counts:     tally.Counts{"lock-overrides": 1},
		},
		"the main checkout is the repo folder": {
			workspaces: []legacy.Workspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/repo", Status: locked}},
			want:       map[string]string{"locks/repo:/repo": `{"lockOverride":true}`},
			counts:     tally.Counts{"lock-overrides": 1},
		},
		"home, deleted and repo-less workspaces hand nothing": {
			workspaces: []legacy.Workspace{
				{ID: "w1", RepositoryID: "r1", Kind: legacy.KindHome, Status: locked},
				{ID: "w2", RepositoryID: "r1", CheckoutPath: "/wt/d", Status: legacy.StatusDeleted, LockOverride: handoffcorpus.LockHeld()},
				{ID: "w3", RepositoryID: "gone", CheckoutPath: "/wt/e", LockOverride: handoffcorpus.LockHeld()},
			},
			want:   map[string]string{},
			counts: tally.Counts{},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			run := RunHandoff(t, handoffcorpus.HandoffCase{Workspaces: tc.workspaces})

			handoffcorpus.RequireHandoff(t, run, tc.want, tc.counts)
		})
	}
}

type discardMoves struct{}

func (discardMoves) Move(
	context.Context,
	thread.ID,
	string,
) error {
	return nil
}

func handoffRoutine(
	t *testing.T,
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
	t.Helper()
	legacyFacts := snapshot.Home{}
	return apply.Routine{Apply: func(
		ctx context.Context,
		env step.Env,
		cp *savepoint.Checkpoints,
	) (
		counts tally.Counts,
		err error,
	) {
		if legacyFacts.Repos, err = records.Repos(ctx); err != nil {
			return nil, err
		}
		if legacyFacts.Workspaces, err = records.Workspaces(ctx); err != nil {
			return nil, err
		}
		if legacyFacts.Chats, _, err = placements.Chats(ctx); err != nil {
			return nil, err
		}
		testutil.WriteFile(t, env.Home, "state/view.db", "rows")
		return migration.ImplsOver(
			migration.ImplArgs{Handoff: store, Moves: discardMoves{}},
			migration.LegacySources{
				Snapshots: spacecorpus.SnapshotSource{Home: legacyFacts},
				Chats:     foldercorpus.RecordedChats{},
				Ledger:    func(home.Home) handoffrecord.Ledger { return ledger },
			},
		)[viewhome.HandOffStep].Apply(ctx, env, cp)
	}}
}

func RunHandoff(
	t *testing.T,
	c handoffcorpus.HandoffCase,
) handoffcorpus.HandoffRun {
	t.Helper()
	return handoffcorpus.RunHandoff(t, c, func(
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
		return handoffRoutine(t, records, placements, ledger, store)
	})
}
