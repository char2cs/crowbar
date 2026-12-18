package operation_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	operationfact "github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/probe"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	_ newthread.StartReader      = operation.Reader(nil)
	_ newthread.RetryReader      = operation.Reader(nil)
	_ newthread.CreateStarter    = operation.Starter(nil)
	_ newthread.SubmitProgress   = operation.Progressor(nil)
	_ newthread.RetryProgress    = operation.Progressor(nil)
	_ newthread.StartProgress    = operation.Progressor(nil)
	_ newthread.CreateSettler    = operation.Settler(nil)
	_ newthread.StartSettler     = operation.Settler(nil)
	_ newthread.FailOperations   = operation.Settler(nil)
	_ reconcile.ThreadOperations = operation.Reader(nil)
	_ reconcile.BootOpReader     = operation.Reader(nil)
	_ reconcile.RetryOperations  = operation.Reader(nil)
	_ reconcile.ThreadCancel     = operation.Settler(nil)
	_ reconcile.BootOpSettler    = operation.Settler(nil)
	_ structure.SpaceStarter     = operation.Starter(nil)
	_ structure.SpaceSettler     = operation.Settler(nil)
)

type emitted struct {
	Name   string `json:"name"`
	Target string `json:"target"`
	Space  string `json:"space"`
}

func facts(
	t *testing.T,
	db *gorm.DB,
) (
	out []emitted,
) {
	t.Helper()
	box, err := outbox.New(context.Background(), db)
	require.NoError(t, err)
	entries, err := box.ReadFrom(context.Background(), 0, 100)
	require.NoError(t, err)
	for _, entry := range entries {
		var fact emitted
		require.NoError(t, json.Unmarshal(entry.Fact, &fact))
		out = append(out, fact)
	}
	return out
}

type Ending func(
	ctx context.Context,
	repo *probe.Repository,
) (
	domainoperation.Operation,
	error,
)

func finishing(
	ctx context.Context,
	repo *probe.Repository,
) (
	domainoperation.Operation,
	error,
) {
	return repo.Finish(ctx, probe.FirstID)
}

func failing(
	ctx context.Context,
	repo *probe.Repository,
) (
	domainoperation.Operation,
	error,
) {
	return repo.Fail(ctx, probe.FirstID, errors.New("boom"))
}

func cancelling(
	ctx context.Context,
	repo *probe.Repository,
) (
	domainoperation.Operation,
	error,
) {
	return repo.Cancel(ctx, probe.FirstID)
}

func TestRunningOperationLifecycle(t *testing.T) {
	t.Parallel()

	tests := []lifecycleCase{
		{name: "finish", end: finishing, wantState: domainoperation.Succeeded},
		{name: "fail", end: failing, wantState: domainoperation.Failed},
		{name: "cancel", end: cancelling, wantState: domainoperation.Cancelled},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type lifecycleCase struct {
	name      string
	end       Ending
	wantState domainoperation.State
}

func (c lifecycleCase) check(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, db := probe.NewRepo(t)
	started, err := repo.Start(ctx, probe.Spec(probe.FirstID, "folder-1"))
	require.NoError(t, err)
	require.Equal(t, domainoperation.Running, started.State)
	_, err = repo.Progress(ctx, probe.FirstID, domainoperation.Item{ID: "a", Label: "A", State: domainoperation.Running})
	require.NoError(t, err)

	settled, err := c.end(ctx, repo)

	require.NoError(t, err)
	assert.Equal(t, c.wantState, settled.State)
	got, err := repo.Get(ctx, probe.FirstID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, settled, *got)
	assert.Equal(t, []emitted{
		{Name: "operation.changed", Target: probe.FirstID, Space: probe.Space},
		{Name: "operation.changed", Target: probe.FirstID, Space: probe.Space},
		{Name: "operation.changed", Target: probe.FirstID, Space: probe.Space},
	}, facts(t, db))
}

func TestStartRefusals(t *testing.T) {
	t.Parallel()

	tests := []refusalCase{
		{name: "same id replays", again: probe.Spec(probe.FirstID, "folder-1")},
		{name: "same id other subject conflicts", again: probe.Spec(probe.FirstID, "folder-2"), wantCode: problem.OperationIDConflict},
		{name: "same kind and subject is busy", again: probe.Spec(probe.SecondID, "folder-1"), wantCode: problem.OperationRunning},
		{name: "other subject runs", again: probe.Spec(probe.SecondID, "folder-2")},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type refusalCase struct {
	name     string
	again    operationfact.Spec
	wantCode problem.Code
}

func (c refusalCase) check(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, _ := probe.NewRepo(t)
	_, err := repo.Start(ctx, probe.Spec(probe.FirstID, "folder-1"))
	require.NoError(t, err)

	_, err = repo.Start(ctx, c.again)

	assert.Equal(t, c.wantCode, codeOf(err))
}

func codeOf(
	err error,
) problem.Code {
	if err == nil {
		return ""
	}
	return problem.CodeOf(err)
}

func TestDismissAndSnapshot(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, _ := probe.NewRepo(t)
	_, err := repo.Start(ctx, probe.Spec(probe.FirstID, "folder-1"))
	require.NoError(t, err)
	_, err = repo.Dismiss(ctx, probe.FirstID)
	require.Equal(t, problem.OperationRunning, problem.CodeOf(err))
	_, err = repo.Record(ctx, probe.Spec(probe.SecondID, "folder-2"), errors.New("boom"))
	require.NoError(t, err)
	require.NoError(t, repo.DismissFailed(ctx, probe.Kind, operationfact.Subject{Space: probe.Space, Folder: "folder-2"}))
	_, err = repo.Finish(ctx, probe.FirstID)
	require.NoError(t, err)

	dismissed, err := repo.Dismiss(ctx, probe.FirstID)

	require.NoError(t, err)
	assert.True(t, dismissed.Dismissed)
	all, err := repo.Snapshot(ctx)
	require.NoError(t, err)
	require.Len(t, all, 2)
	assert.Equal(t, probe.SecondID, all[0].ID)
	assert.True(t, all[0].Dismissed)
	assert.Equal(t, probe.FirstID, all[1].ID)
}

func TestGetUnknownIsNil(t *testing.T) {
	t.Parallel()

	repo, _ := probe.NewRepo(t)

	got, err := repo.Get(context.Background(), probe.FirstID)

	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestCountExpired(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, _ := probe.NewRepo(t)
	started, err := repo.Start(ctx, probe.Spec(probe.FirstID, "folder-1"))
	require.NoError(t, err)
	_, err = repo.Start(ctx, probe.Spec(probe.SecondID, "folder-2"))
	require.NoError(t, err)
	_, err = repo.Finish(ctx, probe.SecondID)
	require.NoError(t, err)

	live, err := repo.CountExpired(ctx, started.CreatedAt)
	require.NoError(t, err)
	late, err := repo.CountExpired(ctx, started.CreatedAt.Add(domainoperation.DefaultLeaseTerm+time.Hour))
	require.NoError(t, err)

	assert.Equal(t, 0, live)
	assert.Equal(t, 1, late)
}

func TestOpenListsOnlyTheOpenOperationsOfAKindInASpace(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, db := probe.NewRepo(t)
	const thirdID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d103"
	const fourthID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d104"
	const fifthID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d105"
	elsewhere := probe.Spec(thirdID, "folder-3")
	elsewhere.Subject.Space = "space-2"
	otherKind := probe.Spec(fourthID, "folder-4")
	otherKind.Kind = domainoperation.Kind("git.remove")
	for _, s := range []operationfact.Spec{probe.Spec(probe.FirstID, "folder-1"), probe.Spec(probe.SecondID, "folder-2"), elsewhere, otherKind, probe.Spec(fifthID, "folder-5")} {
		_, err := repo.Start(ctx, s)
		require.NoError(t, err)
	}
	_, err := repo.Finish(ctx, probe.SecondID)
	require.NoError(t, err)
	var read int64
	require.NoError(t, db.Callback().Query().After("gorm:query").Register("count-rows-read", func(tx *gorm.DB) {
		read += tx.Statement.RowsAffected
	}))

	open, err := repo.Open(ctx, probe.Kind, probe.Space)

	require.NoError(t, err)
	assert.EqualValues(t, 2, read)
	ids := make([]string, 0, len(open))
	for _, op := range open {
		ids = append(ids, op.ID)
	}
	assert.ElementsMatch(t, []string{probe.FirstID, fifthID}, ids)
}

func TestOpenOfThreadReadsOnlyTheOpenOperationsOfThatThread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, db := probe.NewRepo(t)
	const thirdID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d103"
	mine := probe.Spec(probe.FirstID, "folder-1")
	mine.Subject.Thread = "thread-1"
	settled := probe.Spec(probe.SecondID, "folder-2")
	settled.Subject.Thread = "thread-1"
	other := probe.Spec(thirdID, "folder-3")
	other.Subject.Thread = "thread-2"
	for _, s := range []operationfact.Spec{mine, settled, other} {
		_, err := repo.Start(ctx, s)
		require.NoError(t, err)
	}
	_, err := repo.Finish(ctx, probe.SecondID)
	require.NoError(t, err)
	var read int64
	require.NoError(t, db.Callback().Query().After("gorm:query").Register("count-rows-read", func(tx *gorm.DB) {
		read += tx.Statement.RowsAffected
	}))

	open, err := repo.OpenOfThread(ctx, "thread-1")

	require.NoError(t, err)
	assert.EqualValues(t, 1, read)
	require.Len(t, open, 1)
	assert.Equal(t, probe.FirstID, open[0].ID)
}
