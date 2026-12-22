package ownership_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/tests/migration/foldercorpus"
	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_KeysEachFolderByRepoRootWorktreePathOrBranch(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := foldercorpus.NewFoldersCorpus(t, h)
	written := WriteFolders(t, h, corpus)

	tests := []struct {
		name string
		id   string
		key  string
	}{
		{"a repo is keyed by its root", "r1", "repo:/code/p1/app"},
		{"a repo outside the project path is keyed by its root", "r2", "repo:/srv/elsewhere"},
		{"a worktree is keyed by repo root and worktree path", "w1", "repo:/code/p1/app/wt:" + filepath.Join(corpus.Live, "w1")},
		{"a worktree whose path is gone keeps its path in the key", "w2", "repo:/code/p1/app/wt:" + corpus.Missing},
		{"a held placeholder is keyed by repo root and branch", "w3", "repo:/code/p1/app/branch:release"},
		{"an unheld placeholder is keyed by repo root and branch", "w7", "repo:/code/p1/app/branch:lts"},
		{"a worktree of an outside repo is keyed by that repo's root", "w10", "repo:/srv/elsewhere/wt:" + filepath.Join(corpus.Live, "w10")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.key, written.Folders[tt.id].OwnerKey)
		})
	}
}

type discardPending struct{}

func (discardPending) Open(
	context.Context,
	home.Home,
) (
	interface {
		PutFolder(
			ctx context.Context,
			write intake.Write,
		) error
		MintThread(
			ctx context.Context,
			thread intake.Minted,
		) error
		PutOperation(
			ctx context.Context,
			op operation.Operation,
		) error
		Close() error
	},
	error,
) {
	return discardPending{}, nil
}

func (discardPending) PutFolder(
	context.Context,
	intake.Write,
) error {
	return nil
}

func (discardPending) MintThread(
	context.Context,
	intake.Minted,
) error {
	return nil
}

func (discardPending) PutOperation(
	context.Context,
	operation.Operation,
) error {
	return nil
}

func (discardPending) Close() error {
	return nil
}

func (discardPending) Now() time.Time {
	return time.Time{}
}

func RunFolders(
	t *testing.T,
	h home.Home,
	legacyFacts snapshot.Home,
	chats foldercorpus.RecordedChats,
	destination interface {
		Open(
			ctx context.Context,
			h home.Home,
		) (
			interface {
				PutFolder(
					ctx context.Context,
					write intake.Write,
				) error
				MintThread(
					ctx context.Context,
					thread intake.Minted,
				) error
				Close() error
			},
			error,
		)
	},
) error {
	t.Helper()
	return viewhome.RunSteps(t, h, apply.Routines{
		viewhome.FoldersStep: migration.ImplsOver(
			migration.ImplArgs{Folders: destination, Pending: discardPending{}, Clock: discardPending{}},
			migration.LegacySources{Snapshots: spacecorpus.SnapshotSource{Home: legacyFacts}, Chats: chats},
		)[viewhome.FoldersStep],
	})
}

func WriteFolders(
	t *testing.T,
	h home.Home,
	corpus foldercorpus.FoldersCorpus,
) *foldercorpus.RecordedFolders {
	t.Helper()
	written := foldercorpus.NewRecordedFolders()
	require.NoError(t, RunFolders(t, h, corpus.Home, corpus.Chats, written))
	return written
}
