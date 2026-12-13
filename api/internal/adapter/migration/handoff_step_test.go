package migration

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type staticRecords struct {
	repos      []legacyRepository
	workspaces []legacyWorkspace
}

func (r staticRecords) Projects(
	context.Context,
) (
	[]legacyProject,
	error,
) {
	return nil, nil
}

func (r staticRecords) Workspaces(
	context.Context,
) (
	[]legacyWorkspace,
	error,
) {
	return r.workspaces, nil
}

func (r staticRecords) Repos(
	context.Context,
) (
	[]legacyRepository,
	error,
) {
	return r.repos, nil
}

type handoffPlacements struct {
	chats []LegacyChat
}

func (p handoffPlacements) Chats(
	context.Context,
) (
	[]LegacyChat,
	[]string,
	error,
) {
	return p.chats, nil, nil
}

func (p handoffPlacements) Nodes(
	context.Context,
) (
	[]tree.Node,
	error,
) {
	return nil, nil
}

type handoffLedger map[string][]ledger.Row

func (l handoffLedger) Rows(
	_ context.Context,
	chatID string,
) (
	[]ledger.Row,
	error,
) {
	return l[chatID], nil
}

type handoffStore struct {
	records map[string]string
	failOn  string
}

var errPut = errors.New("put refused")

func (s *handoffStore) Put(
	_ context.Context,
	key string,
	value []byte,
) error {
	if key == s.failOn {
		return errPut
	}
	s.records[key] = string(value)
	return nil
}

type handoffCase struct {
	workspaces []legacyWorkspace
	chats      []LegacyChat
	ledgers    handoffLedger
	viewed     string
	failOn     string
}

type handoffRun struct {
	records map[string]string
	counts  migrate.Counts
	again   migrate.Counts
	err     error
}

func runHandoff(
	t *testing.T,
	c handoffCase,
) (
	run handoffRun,
) {
	t.Helper()
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	if c.viewed != "" {
		writeViewed(t, h, c.viewed)
	}
	store := &handoffStore{records: map[string]string{}, failOn: c.failOn}
	impl := HandoffImpl(HandoffSources{
		Records:    staticRecords{repos: []legacyRepository{{ID: "r1", Path: "/repo"}}, workspaces: c.workspaces},
		Placements: handoffPlacements{chats: c.chats},
		Ledger:     c.ledgers,
		Store:      store,
	})
	env := migrate.Env{Home: h, Log: slog.New(slog.DiscardHandler)}
	run.counts, run.err = impl.Apply(context.Background(), env, nil)
	run.again, _ = impl.Apply(context.Background(), env, nil)
	run.records = store.records
	return run
}

func requireHandoff(
	t *testing.T,
	run handoffRun,
	want map[string]string,
	counts migrate.Counts,
) {
	t.Helper()
	require.NoError(t, run.err)
	assert.Equal(t, counts, run.counts)
	assert.Equal(t, counts, run.again)
	assert.Len(t, run.records, len(want))
	for key, value := range want {
		assert.JSONEq(t, value, run.records[key], key)
	}
}

func writeViewed(
	t *testing.T,
	h home.Home,
	body string,
) {
	t.Helper()
	dir := filepath.Join(h.Root(), "shell")
	require.NoError(t, os.MkdirAll(dir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "review-viewed.json"), []byte(body), 0o600))
}

func lockHeld() *bool {
	value := true
	return &value
}

func released() *bool {
	value := false
	return &value
}

func TestHandoffImpl_StoresEveryRecordKindTogether(t *testing.T) {
	run := runHandoff(t, handoffCase{
		workspaces: []legacyWorkspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", LockOverride: lockHeld()}},
		chats:      []LegacyChat{{ID: "c1", Workspace: "w1"}},
		ledgers:    handoffLedger{"c1": {moveRow(t, "feat", "abc", "")}},
		viewed:     `{"w1":{"a.go":"s"}}`,
	})

	requireHandoff(t, run, map[string]string{
		"locks/repo:/repo/wt:/wt/a":   `{"lockOverride":true}`,
		"review/repo:/repo/wt:/wt/a":  `{"a.go":"s"}`,
		"move/repo:/repo/wt:/wt/a/c1": `{"threadId":"c1","branch":"feat","base":"abc"}`,
	}, migrate.Counts{"lock-overrides": 1, "viewed-marks": 1, "pending-moves": 1})
}

func TestHandoffImpl_FailsWhenTheStoreRefuses(t *testing.T) {
	run := runHandoff(t, handoffCase{
		workspaces: []legacyWorkspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", LockOverride: lockHeld()}},
		failOn:     "locks/repo:/repo/wt:/wt/a",
	})

	require.ErrorIs(t, run.err, errPut)
}
