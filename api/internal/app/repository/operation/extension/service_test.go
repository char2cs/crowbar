package extension_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	operationextension "github.com/char2cs/crowbar/api/internal/app/repository/operation/extension"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/probe"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	extensionoperation "github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
)

var (
	_ extensionoperation.Starter   = operationextension.Operations(nil)
	_ extensionoperation.Lease     = operationextension.Operations(nil)
	_ extensionoperation.Canceller = operationextension.Operations(nil)
	_ extensionoperation.Finisher  = operationextension.Operations(nil)
)

const gitExtension = domainextension.ID("git")

func startedExtension(
	t *testing.T,
) (
	repo *probe.Repository,
	extension operationextension.Operations,
	id string,
) {
	t.Helper()
	ctx := context.Background()
	repo, db := probe.NewRepo(t)
	at := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	extension, err := operationextension.New(ctx, db, probe.NewStepClock(&at))
	require.NoError(t, err)
	id, err = extension.Start(ctx, gitExtension, "space-1", probe.Kind, "Adding worktree", "wt-key", probe.ThreadID, origin.User())
	require.NoError(t, err)
	return repo, extension, id
}

func TestExtensionOperationsStart(t *testing.T) {
	t.Parallel()

	repo, _, id := startedExtension(t)

	held, err := repo.Get(context.Background(), id)

	require.NoError(t, err)
	require.NotNil(t, held)
	assert.Equal(t, domainoperation.Running, held.State)
	assert.Equal(t, probe.Kind, held.Kind)
	assert.Equal(t, "space-1", held.Space)
	assert.Equal(t, "wt-key", held.Folder)
	assert.Equal(t, "space-1", held.Space)
	assert.Equal(t, probe.ThreadID, held.Thread)
}

func TestExtensionOperationsStartRefusesTheSameWorkTwice(t *testing.T) {
	t.Parallel()

	_, extension, _ := startedExtension(t)

	_, err := extension.Start(context.Background(), gitExtension, "space-1", probe.Kind, "again", "wt-key", probe.ThreadID, origin.User())

	require.Error(t, err)
}

func TestExtensionOperationsLease(t *testing.T) {
	t.Parallel()

	tests := []extensionLeaseCase{
		{name: "renew keeps it running", act: "renew"},
		{name: "save-state keeps what a retry needs", act: "save", wantRetry: `{"branch":"feat-x"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type extensionLeaseCase struct {
	name      string
	act       string
	wantRetry string
}

func (c extensionLeaseCase) check(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, extension, id := startedExtension(t)

	switch c.act {
	case "renew":
		require.NoError(t, extension.Renew(ctx, id))
	case "save":
		require.NoError(t, extension.SaveState(ctx, id, json.RawMessage(c.wantRetry)))
	}

	held, err := repo.Get(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, domainoperation.Running, held.State)
	assert.Equal(t, c.wantRetry, string(held.RetryState))
}

func TestExtensionOperationsCancelled(t *testing.T) {
	t.Parallel()

	tests := []extensionCancelledCase{
		{name: "a running operation is not cancelled"},
		{name: "a cancelled operation is", cancel: true, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type extensionCancelledCase struct {
	name   string
	cancel bool
	want   bool
}

func (c extensionCancelledCase) check(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, extension, id := startedExtension(t)
	if c.cancel {
		_, err := repo.Cancel(ctx, id)
		require.NoError(t, err)
	}

	got, err := extension.Cancelled(ctx, id)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}

func TestExtensionOperationsFinish(t *testing.T) {
	t.Parallel()

	tests := []extensionFinishCase{
		{name: "succeed settles it", act: "succeed", wantState: domainoperation.Succeeded},
		{name: "fail records the reason", act: "fail", wantState: domainoperation.Failed, wantError: "git is off"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type extensionFinishCase struct {
	name      string
	act       string
	wantState domainoperation.State
	wantError string
}

func (c extensionFinishCase) check(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, extension, id := startedExtension(t)

	switch c.act {
	case "succeed":
		require.NoError(t, extension.Succeed(ctx, id, "Worktree ready"))
	case "fail":
		require.NoError(t, extension.Fail(ctx, id, c.wantError))
	}

	held, err := repo.Get(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, c.wantState, held.State)
	if c.wantError != "" {
		require.NotNil(t, held.Error)
		assert.Equal(t, c.wantError, held.Error.Message)
	}
}

func TestNewExtensionOperationsRefusesClosedDatabase(t *testing.T) {
	t.Parallel()

	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	sql, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sql.Close())

	_, err = operationextension.New(context.Background(), db, probe.TickClock{})

	require.Error(t, err)
}
