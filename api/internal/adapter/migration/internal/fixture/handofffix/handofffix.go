package handofffix

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

var ErrPut = errors.New("put refused")

type handoffRun struct {
	records map[string]string
	counts  tally.Counts
	again   tally.Counts
	Err     error
}

func RunHandoff(
	t *testing.T,
	c HandoffCase,
) (
	run handoffRun,
) {
	t.Helper()
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	if c.Viewed != "" {
		WriteViewed(t, h, c.Viewed)
	}
	store := &handoffStore{records: map[string]string{}, failOn: c.FailOn}
	impl := handoff.Impl(handoff.Sources{
		Records:    staticRecords{repos: []workspace.Repository{{ID: "r1", Path: "/repo"}}, workspaces: c.Workspaces},
		Placements: handoffPlacements{chats: c.Chats},
		Ledger:     c.Ledgers,
		Store:      store,
	})
	env := step.Env{Home: h, Log: slog.New(slog.DiscardHandler)}
	run.counts, run.Err = impl.Apply(context.Background(), env, nil)
	run.again, _ = impl.Apply(context.Background(), env, nil)
	run.records = store.records
	return run
}

func RequireHandoff(
	t *testing.T,
	run handoffRun,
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
	require.NoError(t, os.MkdirAll(dir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "review-viewed.json"), []byte(body), 0o600))
}

func LockHeld() *bool {
	value := true
	return &value
}

func Released() *bool {
	value := false
	return &value
}
