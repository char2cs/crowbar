package command_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	extensionoperation "github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
)

var (
	_ extensionoperation.Starter   = (*command.Extension)(nil)
	_ extensionoperation.Lease     = (*command.Extension)(nil)
	_ extensionoperation.Canceller = (*command.Extension)(nil)
	_ extensionoperation.Finisher  = (*command.Extension)(nil)
)

const gitExtension = domainextension.ID("git")

func startedExtension(
	t *testing.T,
) (
	repo *Repository,
	extension *command.Extension,
	id string,
) {
	t.Helper()
	ctx := context.Background()
	repo, _ = NewRepo(t)
	extension = repo.Roles.Extension
	id, err := extension.Start(ctx, gitExtension, "space-1", Kind, "Adding worktree", "wt-key", ThreadID, event.UserOrigin())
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
	assert.Equal(t, Kind, held.Kind)
	assert.Equal(t, "space-1", held.Space)
	assert.Equal(t, "wt-key", held.Folder)
	assert.Equal(t, "space-1", held.Space)
	assert.Equal(t, ThreadID, held.Thread)
}

func TestExtensionOperationsStartRefusesTheSameWorkTwice(t *testing.T) {
	t.Parallel()

	_, extension, _ := startedExtension(t)

	_, err := extension.Start(context.Background(), gitExtension, "space-1", Kind, "again", "wt-key", ThreadID, event.UserOrigin())

	require.Error(t, err)
}

func TestExtensionOperationsLease(t *testing.T) {
	t.Parallel()

	tests := []extensionLeaseCase{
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

	if c.act == "save" {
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

func TestExtensionOperationsProgress(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, extension, id := startedExtension(t)
	before, err := repo.Get(ctx, id)
	require.NoError(t, err)
	percent := uint8(40)

	require.NoError(t, extension.Progress(ctx, id, &percent, "cloning"))
	first, err := repo.Get(ctx, id)
	require.NoError(t, err)
	require.NoError(t, extension.Progress(ctx, id, nil, "checking out"))
	second, err := repo.Get(ctx, id)
	require.NoError(t, err)

	assert.Equal(t, domainoperation.Progress{Percent: &percent, Text: "cloning"}, first.Progress)
	assert.Equal(t, domainoperation.Progress{Text: "checking out"}, second.Progress)
	assert.True(t, first.Lease.Until.After(before.Lease.Until))
}

func TestExtensionOperationsLapse(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo, extension, id := startedExtension(t)
	release := extension.Hold(id)
	defer release()

	unapproved := problem.Problem{Code: problem.NeedsApproval, Message: "Git needs approval in Settings › Extensions", Extension: "git"}

	require.NoError(t, extension.Lapse(ctx, id, unapproved))
	held, err := repo.Get(ctx, id)
	require.NoError(t, err)
	progressErr := extension.Progress(ctx, id, nil, "late")
	again := extension.Lapse(ctx, id, problem.Problem{Code: problem.Timeout, Message: "timed out"})

	assert.Equal(t, domainoperation.Lapsed, held.State)
	assert.Equal(t, &unapproved, held.Error)
	assert.Equal(t, unapproved.Message, held.Lease.Reason)
	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(progressErr))
	assert.Equal(t, problem.Conflict, problem.CodeOf(again))
}
