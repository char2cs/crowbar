package handoffcorpus

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const (
	groupDirMode  os.FileMode = 0o750
	ownerFileMode os.FileMode = 0o600
)

var ErrPut = errors.New("put refused")

type HandoffRun struct {
	records map[string]string
	counts  tally.Counts
	again   tally.Counts
	Err     error
}

func RunHandoff(
	t *testing.T,
	c HandoffCase,
	build func(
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
	) apply.Routine,
) (
	run HandoffRun,
) {
	t.Helper()
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	if c.Viewed != "" {
		WriteViewed(t, h, c.Viewed)
	}
	store := &handoffStore{records: map[string]string{}, failOn: c.FailOn}
	impl := build(
		staticRecords{repos: []legacy.Repository{{ID: "r1", Path: "/repo"}}, workspaces: c.Workspaces},
		handoffPlacements{chats: c.Chats},
		c.Ledgers,
		store,
	)
	env := step.Env{Home: h, Log: slog.New(slog.DiscardHandler)}
	run.counts, run.Err = impl.Apply(context.Background(), env, nil)
	again, againErr := impl.Apply(context.Background(), env, nil)
	assert.Equal(t, run.Err == nil, againErr == nil)
	run.again = again
	run.records = store.records
	return run
}

func RequireHandoff(
	t *testing.T,
	run HandoffRun,
	want map[string]string,
	counts tally.Counts,
) {
	t.Helper()
	require.NoError(t, run.Err)
	assert.Equal(t, counts, run.counts)
	assert.Equal(t, counts, run.again)
	assert.Len(t, run.records, len(want))
	for key, value := range want {
		assert.JSONEq(t, value, run.records[key], key)
	}
}

func WriteViewed(
	t *testing.T,
	h home.Home,
	body string,
) {
	t.Helper()
	dir := filepath.Join(h.Root(), "shell")
	require.NoError(t, os.MkdirAll(dir, groupDirMode))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "review-viewed.json"), []byte(body), ownerFileMode))
}

func LockHeld() *bool {
	value := true
	return &value
}

func Released() *bool {
	value := false
	return &value
}
