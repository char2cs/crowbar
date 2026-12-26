package folderplan_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var errMint = errors.New("mint refused")

type putSession struct {
	puts   int
	mints  int
	refuse error
}

func (s *putSession) PutFolder(
	context.Context,
	intake.Write,
) error {
	s.puts++
	return nil
}

func (s *putSession) MintThread(
	context.Context,
	intake.Minted,
) error {
	s.mints++
	return s.refuse
}

func (s *putSession) Close() error {
	return nil
}

func onePlan(
	context.Context,
	step.Env,
) (
	change.Plan,
	error,
) {
	return change.Plan{Actions: []change.Action{{Kind: change.Record, Subject: "put", Count: 1}}}, nil
}

func inCheckpoints(
	t *testing.T,
	run func(cp *savepoint.Checkpoints),
) {
	t.Helper()
	cat, err := migrate.NewCatalog(step.Step{Number: 1, Name: "put", Phase: step.PreOpen, Plan: onePlan, Recurs: true})
	require.NoError(t, err)
	sess, err := migrate.Begin(t.Context(), testutil.FixtureHome(t), cat, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	require.NoError(t, sess.RunPreOpen(t.Context(), apply.Routines{1: {Apply: func(
		_ context.Context,
		_ step.Env,
		cp *savepoint.Checkpoints,
	) (
		tally.Counts,
		error,
	) {
		run(cp)
		return nil, nil
	}}}))
}

type putCase struct {
	name   string
	item   folderplan.Item
	refuse error
	puts   int
	mints  int
}

func runPutCase(
	t *testing.T,
	tt putCase,
) {
	t.Helper()
	session := &putSession{refuse: tt.refuse}

	inCheckpoints(t, func(cp *savepoint.Checkpoints) {
		putTwice(t, session, cp, tt.item, tt.refuse)
	})

	assert.Equal(t, tt.puts, session.puts)
	assert.Equal(t, tt.mints, session.mints)
}

func TestPutFolderItem(t *testing.T) {
	owned := folderplan.Item{Folder: folder.Folder{ID: "f"}}
	minted := folderplan.Item{Folder: folder.Folder{ID: "f"}, Mint: "owner-f"}
	tests := []putCase{
		{name: "no folder", item: folderplan.Item{}},
		{name: "folder only, put once", item: owned, puts: 1},
		{name: "minted each attempt", item: minted, puts: 1, mints: 2},
		{name: "a refused mint", item: minted, refuse: errMint, puts: 1, mints: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { runPutCase(t, tt) })
	}
}

func putTwice(
	t *testing.T,
	session folderplan.Session,
	cp *savepoint.Checkpoints,
	item folderplan.Item,
	want error,
) {
	t.Helper()
	for range 2 {
		assert.ErrorIs(t, folderplan.PutFolderItem(t.Context(), session, cp, "scope", item), want)
	}
}
